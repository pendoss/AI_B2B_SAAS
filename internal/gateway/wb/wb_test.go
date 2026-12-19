package wb

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func makeToken(t *testing.T, claims map[string]any) string {
	t.Helper()
	b, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	enc := base64.RawURLEncoding.EncodeToString
	return enc([]byte(`{"alg":"ES256","typ":"JWT"}`)) + "." + enc(b) + ".sig"
}

func bits(s ...Scope) uint64 {
	var v uint64
	for _, x := range s {
		v |= 1 << uint(x)
	}
	return v
}

var now = time.Date(2026, 11, 13, 12, 0, 0, 0, time.UTC)

func TestParseToken(t *testing.T) {
	tok := makeToken(t, map[string]any{
		"id": "tid", "sid": "seller-1", "exp": now.Add(24 * time.Hour).Unix(),
		"s": bits(ScopeContent, ScopeFeedbacks, ScopeReadOnly), "t": false, "acc": 1,
	})
	c, err := ParseToken(tok, now)
	if err != nil {
		t.Fatal(err)
	}
	if c.SellerID != "seller-1" || c.Sandbox || c.Kind != KindBase || !c.ReadOnly() {
		t.Fatalf("unexpected claims: %+v", c)
	}
	if got := c.MissingFor(ScopeContent, ScopeFeedbacks); len(got) != 0 {
		t.Fatalf("missing = %v", got)
	}
	if got := c.Scopes(); len(got) != 2 || got[0] != "content" || got[1] != "feedbacks" {
		t.Fatalf("scopes = %v", got)
	}
}

func TestParseTokenErrors(t *testing.T) {
	if _, err := ParseToken("not-a-jwt", now); !errors.Is(err, ErrMalformedToken) {
		t.Fatalf("want malformed, got %v", err)
	}
	if _, err := ParseToken(makeToken(t, map[string]any{"exp": now.Add(time.Hour).Unix()}), now); !errors.Is(err, ErrMalformedToken) {
		t.Fatalf("no sid: want malformed, got %v", err)
	}
	expired := makeToken(t, map[string]any{"sid": "s", "exp": now.Add(-time.Hour).Unix()})
	if _, err := ParseToken(expired, now); !errors.Is(err, ErrTokenExpired) {
		t.Fatalf("want expired, got %v", err)
	}
}

func TestMissingAndCovers(t *testing.T) {
	onlyContent, _ := ParseToken(makeToken(t, map[string]any{"sid": "s", "exp": now.Add(time.Hour).Unix(), "s": bits(ScopeContent)}), now)
	full, _ := ParseToken(makeToken(t, map[string]any{"sid": "s", "exp": now.Add(time.Hour).Unix(), "s": bits(ScopeContent, ScopeFeedbacks, ScopeReadOnly)}), now)
	if got := onlyContent.MissingFor(ScopeContent, ScopeFeedbacks); len(got) != 1 || got[0] != "feedbacks" {
		t.Fatalf("missing = %v", got)
	}
	if !full.Covers(onlyContent) || onlyContent.Covers(full) {
		t.Fatal("covers is wrong")
	}
}

func TestLast4(t *testing.T) {
	if Last4(" abcdef ") != "cdef" || Last4("ab") != "ab" {
		t.Fatal("last4")
	}
}

func noSleep(context.Context, time.Duration) error { return nil }

func TestPingAndAuthHeader(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"TS":"2026-11-12T10:29:18Z","Status":"OK"}`))
	}))
	defer srv.Close()
	hosts := Hosts{APIContent: srv.URL, APIFeedbacks: srv.URL}
	if err := NewClient(srv.Client(), "tok", false, WithHosts(hosts), withSleep(noSleep)).Ping(context.Background(), APIContent); err != nil {
		t.Fatal(err)
	}
	err := NewClient(srv.Client(), "bad", false, WithHosts(hosts), withSleep(noSleep)).Ping(context.Background(), APIFeedbacks)
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("want unauthorized, got %v", err)
	}
}

func TestRetryOn429And5xx(t *testing.T) {
	var n atomic.Int32
	var slept []time.Duration
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch n.Add(1) {
		case 1:
			w.Header().Set("X-Ratelimit-Retry", "7")
			w.WriteHeader(http.StatusTooManyRequests)
		case 2:
			w.WriteHeader(http.StatusBadGateway)
		default:
			_, _ = w.Write([]byte(`{"Status":"OK"}`))
		}
	}))
	defer srv.Close()
	sleep := func(_ context.Context, d time.Duration) error {
		if d >= time.Second && d%time.Second == 0 { // паузы повторов; интервал лимита — дробный
			slept = append(slept, d)
		}
		return nil
	}
	c := NewClient(srv.Client(), "tok", false, WithHosts(Hosts{APIContent: srv.URL}), withSleep(sleep))
	if err := c.Ping(context.Background(), APIContent); err != nil {
		t.Fatal(err)
	}
	if n.Load() != 3 {
		t.Fatalf("requests = %d", n.Load())
	}
	if len(slept) != 2 || slept[0] != 7*time.Second || slept[1] != time.Second {
		t.Fatalf("slept = %v", slept)
	}
}

func TestRetriesExhausted(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	c := NewClient(srv.Client(), "tok", false, WithHosts(Hosts{APIContent: srv.URL}), WithMaxRetries(2), withSleep(noSleep))
	if err := c.Ping(context.Background(), APIContent); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("want unavailable, got %v", err)
	}
}

func TestListCardsPagination(t *testing.T) {
	var bodies []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/content/v2/get/cards/list" || r.Method != http.MethodPost {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		bodies = append(bodies, b)
		if len(bodies) == 1 {
			_, _ = w.Write([]byte(`{"cards":[{"nmID":11,"imtID":5,"title":"Куртка","brand":"Север",
				"photos":[{"big":"https://basket-01.wbbasket.ru/big/1.webp","c246x328":"https://x/small.webp"}],
				"characteristics":[{"id":1,"name":"Цвет","value":["синий"]},{"id":2,"name":"Вес","value":1.5}],
				"updatedAt":"2026-11-01T10:00:00Z"}],
				"cursor":{"updatedAt":"2026-11-01T10:00:00Z","nmID":11,"total":100}}`))
			return
		}
		_, _ = w.Write([]byte(`{"cards":[],"cursor":{"updatedAt":"2026-11-01T10:00:00Z","nmID":11,"total":0}}`))
	}))
	defer srv.Close()
	c := NewClient(srv.Client(), "tok", false, WithHosts(Hosts{APIContent: srv.URL}), withSleep(noSleep))

	p1, err := c.ListCards(context.Background(), CardsCursor{})
	if err != nil {
		t.Fatal(err)
	}
	if p1.Done || len(p1.Cards) != 1 || p1.Next.NmID != 11 {
		t.Fatalf("page1 = %+v", p1)
	}
	card := p1.Cards[0]
	if card.Photos[0].Best() != "https://basket-01.wbbasket.ru/big/1.webp" || len(card.Characteristics) != 2 {
		t.Fatalf("card = %+v", card)
	}
	p2, err := c.ListCards(context.Background(), p1.Next)
	if err != nil {
		t.Fatal(err)
	}
	if !p2.Done {
		t.Fatal("page2 should be last")
	}
	cur := bodies[1]["settings"].(map[string]any)["cursor"].(map[string]any)
	if cur["nmID"].(float64) != 11 || cur["limit"].(float64) != 100 {
		t.Fatalf("second cursor = %v", cur)
	}
	if _, ok := bodies[0]["settings"].(map[string]any)["cursor"].(map[string]any)["nmID"]; ok {
		t.Fatal("first request must not send nmID")
	}
}

func TestRateIntervalPerAPI(t *testing.T) {
	var waits []time.Duration
	c := NewClient(nil, "tok", false, withSleep(func(_ context.Context, d time.Duration) error { waits = append(waits, d); return nil }))
	ctx := context.Background()
	_ = c.wait(ctx, APIContent)
	_ = c.wait(ctx, APIContent)
	_ = c.wait(ctx, APIFeedbacks)
	if waits[1] < 500*time.Millisecond || waits[2] > 50*time.Millisecond {
		t.Fatalf("waits = %v", waits)
	}
}

// big — первым: hq приходит у каждого фото, но у старых фото его нет на CDN (404).
func TestPhotoBest(t *testing.T) {
	cases := []struct {
		p    Photo
		want string
	}{
		{Photo{HQ: "hq", Big: "big", C516x688: "c516"}, "big"},
		{Photo{HQ: "hq", C516x688: "c516"}, "c516"},
		{Photo{HQ: "hq", C246x328: "c246"}, "hq"},
		{Photo{TM: "tm"}, "tm"},
		{Photo{}, ""},
	}
	for _, c := range cases {
		if got := c.p.Best(); got != c.want {
			t.Errorf("Best(%+v) = %q, want %q", c.p, got, c.want)
		}
	}
}
