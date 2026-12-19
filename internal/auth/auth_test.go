package auth

// Сессия и защита от CSRF проверяются без базы: поиск сессии подменен заглушкой,
// вызовы записываются.

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
)

// stubResolver — заглушка поиска сессии, она же записывает, с каким хешем ее вызвали.
type stubResolver struct {
	id      uuid.UUID
	expires time.Time
	ok      bool
	err     error
	calls   [][]byte
}

func (s *stubResolver) Resolve(_ context.Context, hash []byte) (uuid.UUID, time.Time, bool, error) {
	s.calls = append(s.calls, hash)
	return s.id, s.expires, s.ok, s.err
}

func TestMiddleware(t *testing.T) {
	ws := uuid.Must(uuid.NewV7())
	errDB := errors.New("db down")
	until := time.Now().Add(time.Hour)
	cases := []struct {
		name      string
		cookie    string
		res       stubResolver
		wantWS    bool
		wantCalls int
		wantErr   error
	}{
		{name: "без cookie сессию не ищем", wantCalls: 0},
		{name: "пустая cookie", cookie: "", wantCalls: 0},
		{name: "живая сессия", cookie: "tok", res: stubResolver{id: ws, expires: until, ok: true}, wantWS: true, wantCalls: 1},
		{name: "неизвестная или истекшая сессия", cookie: "tok", res: stubResolver{}, wantCalls: 1},
		{name: "сбой базы не пускает в кабинет", cookie: "tok", res: stubResolver{id: ws, ok: true, err: errDB}, wantCalls: 1, wantErr: errDB},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := c.res
			var gotErr error
			var gotWS uuid.UUID
			var gotUntil time.Time
			var signedIn, served bool
			h := Middleware(&res, func(_ context.Context, err error) { gotErr = err })(
				http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
					served = true
					gotWS, signedIn = WorkspaceID(r.Context())
					gotUntil = Expires(r.Context())
				}))
			r := httptest.NewRequest(http.MethodGet, "/v1/me", nil)
			if c.cookie != "" || c.name == "пустая cookie" {
				r.AddCookie(&http.Cookie{Name: CookieName, Value: c.cookie})
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)

			if !served {
				t.Fatal("запрос должен дойти до хендлера: 401 решает он")
			}
			if signedIn != c.wantWS || (c.wantWS && gotWS != ws) {
				t.Fatalf("workspace = %v %v", gotWS, signedIn)
			}
			if c.wantWS != gotUntil.Equal(until) {
				t.Fatalf("конец сессии = %v", gotUntil)
			}
			if len(res.calls) != c.wantCalls {
				t.Fatalf("resolve calls = %d", len(res.calls))
			}
			if c.wantCalls == 1 && !bytes.Equal(res.calls[0], Hash("tok")) {
				t.Fatal("в базу должен уходить хеш токена, а не сам токен")
			}
			if !errors.Is(gotErr, c.wantErr) {
				t.Fatalf("onError = %v", gotErr)
			}
			if set := w.Header().Get("Set-Cookie"); set != "" {
				t.Fatalf("запрос не должен переставлять cookie: %q", set)
			}
		})
	}
}

func TestRequireOrigin(t *testing.T) {
	const admin = "https://wbsite-admin.larek.tech"
	allowed := func(o string) bool { return o == admin }
	cases := []struct {
		method, origin string
		want           int
	}{
		{http.MethodGet, "https://evil.example", 200},
		{http.MethodHead, "https://evil.example", 200},
		{http.MethodOptions, "https://evil.example", 200},
		{http.MethodPost, admin, 200},
		{http.MethodPut, admin, 200},
		{http.MethodDelete, admin, 200},
		{http.MethodPost, "", 200}, // не браузер
		{http.MethodPost, "https://evil.example", 403},
		{http.MethodPut, "https://evil.example", 403},
		{http.MethodDelete, "https://evil.example", 403},
		{http.MethodPatch, "null", 403},
	}
	for _, c := range cases {
		served := false
		h := RequireOrigin(allowed)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { served = true }))
		r := httptest.NewRequest(c.method, "/v1/session", nil)
		if c.origin != "" {
			r.Header.Set("Origin", c.origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.want || served != (c.want == 200) {
			t.Errorf("%s origin=%q: code = %d, served = %v", c.method, c.origin, w.Code, served)
		}
	}
}

func TestTokenAndCookie(t *testing.T) {
	tok1, hash1, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	tok2, hash2, _ := NewToken()
	if tok1 == tok2 || bytes.Equal(hash1, hash2) {
		t.Fatal("токены сессий должны быть разными")
	}
	if len(tok1) < 43 || len(hash1) != 32 || !bytes.Equal(hash1, Hash(tok1)) {
		t.Fatalf("token = %q, hash len = %d", tok1, len(hash1))
	}

	expires := time.Now().Add(TTL)
	w := httptest.NewRecorder()
	SetCookie(w, tok1, expires)
	set := w.Result().Cookies()[0]
	if set.Name != CookieName || set.Value != tok1 || !set.HttpOnly || !set.Secure || set.Path != "/" ||
		set.SameSite != http.SameSiteLaxMode || set.Expires.Unix() != expires.Unix() {
		t.Fatalf("cookie = %+v", set)
	}

	w = httptest.NewRecorder()
	ClearCookie(w)
	cleared := w.Result().Cookies()[0]
	if cleared.Name != CookieName || cleared.Value != "" || cleared.MaxAge >= 0 || !cleared.HttpOnly || !cleared.Secure {
		t.Fatalf("cleared = %+v", cleared)
	}
}
