package wb

// Защитные тесты клиента WB: фиксируют поведение do() перед рефакторингом —
// какие ответы повторяются, с какими паузами, что возвращается вызывающему.

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// recorder считает запросы и паузы повторов (целые секунды; интервал лимита — дробный).
type recorder struct {
	requests atomic.Int32
	slept    []time.Duration
}

func (r *recorder) sleep(_ context.Context, d time.Duration) error {
	if d >= time.Second && d%time.Second == 0 {
		r.slept = append(r.slept, d)
	}
	return nil
}

func serve(t *testing.T, rec *recorder, h func(n int32, w http.ResponseWriter, r *http.Request)) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h(rec.requests.Add(1), w, r)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func client(srv *httptest.Server, rec *recorder, opts ...Option) *Client {
	opts = append([]Option{WithHosts(Hosts{APIContent: srv.URL, APIFeedbacks: srv.URL, APICommon: srv.URL}), withSleep(rec.sleep)}, opts...)
	return NewClient(srv.Client(), "tok", false, opts...)
}

func TestNoRetryOnClientErrors(t *testing.T) {
	for _, tc := range []struct {
		status int
		check  func(error) bool
	}{
		{http.StatusUnauthorized, func(err error) bool { return errors.Is(err, ErrUnauthorized) }},
		{http.StatusForbidden, func(err error) bool { return errors.Is(err, ErrForbidden) }},
		{http.StatusBadRequest, func(err error) bool {
			return err != nil && err.Error() == `wb: GET /ping: status 400: {"title":"bad"}`
		}},
		{http.StatusNotFound, func(err error) bool { return err != nil && strings.Contains(err.Error(), "status 404") }},
	} {
		rec := &recorder{}
		srv := serve(t, rec, func(_ int32, w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(tc.status)
			_, _ = w.Write([]byte(`{"title":"bad"}`))
		})
		err := client(srv, rec).Ping(context.Background(), APIContent)
		if !tc.check(err) {
			t.Errorf("%d: err = %v", tc.status, err)
		}
		if rec.requests.Load() != 1 || len(rec.slept) != 0 {
			t.Errorf("%d: requests = %d, slept = %v", tc.status, rec.requests.Load(), rec.slept)
		}
	}
}

func TestLongErrorBodyIsTruncated(t *testing.T) {
	rec := &recorder{}
	srv := serve(t, rec, func(_ int32, w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(strings.Repeat("x", 400)))
	})
	err := client(srv, rec).Ping(context.Background(), APIContent)
	if err == nil || !strings.HasSuffix(err.Error(), strings.Repeat("x", 300)+"…") {
		t.Fatalf("err = %v", err)
	}
}

func TestBackoffDoublesUntilRetriesExhausted(t *testing.T) {
	rec := &recorder{}
	srv := serve(t, rec, func(_ int32, w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	err := client(srv, rec).Ping(context.Background(), APIContent) // maxRetries по умолчанию — 4
	if !errors.Is(err, ErrUnavailable) || err.Error() != "wb: api unavailable: status 503" {
		t.Fatalf("err = %v", err)
	}
	want := []time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second}
	if rec.requests.Load() != 5 || !equal(rec.slept, want) {
		t.Fatalf("requests = %d, slept = %v", rec.requests.Load(), rec.slept)
	}
}

func Test429WithoutRetryHeaderUsesBackoff(t *testing.T) {
	rec := &recorder{}
	srv := serve(t, rec, func(n int32, w http.ResponseWriter, _ *http.Request) {
		if n <= 2 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{"Status":"OK"}`))
	})
	if err := client(srv, rec).Ping(context.Background(), APIContent); err != nil {
		t.Fatal(err)
	}
	if !equal(rec.slept, []time.Duration{time.Second, 2 * time.Second}) {
		t.Fatalf("slept = %v", rec.slept)
	}
}

func TestRetryHeaderDoesNotAdvanceBackoff(t *testing.T) {
	rec := &recorder{}
	srv := serve(t, rec, func(n int32, w http.ResponseWriter, _ *http.Request) {
		switch n {
		case 1:
			w.WriteHeader(http.StatusBadGateway)
		case 2:
			w.Header().Set("X-Ratelimit-Retry", "3")
			w.WriteHeader(http.StatusTooManyRequests)
		case 3:
			w.WriteHeader(http.StatusBadGateway)
		default:
			_, _ = w.Write([]byte(`{"Status":"OK"}`))
		}
	})
	if err := client(srv, rec).Ping(context.Background(), APIContent); err != nil {
		t.Fatal(err)
	}
	// 1 с (бэкофф) → 3 с (заголовок) → 2 с (бэкофф продолжается с того же шага)
	if !equal(rec.slept, []time.Duration{time.Second, 3 * time.Second, 2 * time.Second}) {
		t.Fatalf("slept = %v", rec.slept)
	}
}

func TestRetryHeaderConsumesAttempts(t *testing.T) {
	rec := &recorder{}
	srv := serve(t, rec, func(_ int32, w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Ratelimit-Retry", "1")
		w.WriteHeader(http.StatusTooManyRequests)
	})
	err := client(srv, rec, WithMaxRetries(2)).Ping(context.Background(), APIContent)
	if err != ErrRateLimited {
		t.Fatalf("err = %v", err)
	}
	// После последней попытки клиент не ждёт: паузы только между попытками.
	if rec.requests.Load() != 3 || !equal(rec.slept, []time.Duration{time.Second, time.Second}) {
		t.Fatalf("requests = %d, slept = %v", rec.requests.Load(), rec.slept)
	}
}

func TestDeadlineStopsWaiting(t *testing.T) {
	t.Run("retry header longer than deadline", func(t *testing.T) {
		rec := &recorder{}
		srv := serve(t, rec, func(_ int32, w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("X-Ratelimit-Retry", "30")
			w.WriteHeader(http.StatusTooManyRequests)
		})
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := client(srv, rec).Ping(ctx, APIContent); err != ErrRateLimited {
			t.Fatalf("err = %v", err)
		}
		if rec.requests.Load() != 1 || len(rec.slept) != 0 {
			t.Fatalf("requests = %d, slept = %v", rec.requests.Load(), rec.slept)
		}
	})
	t.Run("backoff longer than deadline", func(t *testing.T) {
		rec := &recorder{}
		srv := serve(t, rec, func(_ int32, w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		})
		ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
		defer cancel()
		err := client(srv, rec).Ping(ctx, APIContent)
		if err == nil || err.Error() != "wb: api unavailable: status 500" {
			t.Fatalf("err = %v", err)
		}
		// 1 с влезает, 2 с — уже нет
		if rec.requests.Load() != 2 || !equal(rec.slept, []time.Duration{time.Second}) {
			t.Fatalf("requests = %d, slept = %v", rec.requests.Load(), rec.slept)
		}
	})
}

func TestNetworkErrorIsRetriedAsUnavailable(t *testing.T) {
	rec := &recorder{}
	srv := serve(t, rec, func(_ int32, w http.ResponseWriter, _ *http.Request) {})
	url := srv.URL
	srv.Close() // соединение будет отклонено
	c := NewClient(&http.Client{Timeout: time.Second}, "tok", false,
		WithHosts(Hosts{APIContent: url}), WithMaxRetries(1), withSleep(rec.sleep))
	err := c.Ping(context.Background(), APIContent)
	if !errors.Is(err, ErrUnavailable) || !strings.HasPrefix(err.Error(), "wb: api unavailable: ") {
		t.Fatalf("err = %v", err)
	}
	if !equal(rec.slept, []time.Duration{time.Second}) {
		t.Fatalf("slept = %v", rec.slept)
	}
}

func TestCanceledContextIsReturned(t *testing.T) {
	rec := &recorder{}
	srv := serve(t, rec, func(_ int32, w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	})
	ctx, cancel := context.WithCancel(context.Background())
	c := client(srv, rec, withSleep(func(context.Context, time.Duration) error {
		cancel()
		return context.Canceled
	}))
	if err := c.Ping(ctx, APIContent); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
}

func TestRequestHeadersAndBody(t *testing.T) {
	rec := &recorder{}
	var got []*http.Request
	var bodies []string
	srv := serve(t, rec, func(_ int32, w http.ResponseWriter, r *http.Request) {
		b := new(strings.Builder)
		_, _ = io_copy(b, r)
		got = append(got, r)
		bodies = append(bodies, b.String())
		if r.URL.Path == "/ping" {
			_, _ = w.Write([]byte(`{"Status":"OK"}`))
			return
		}
		_, _ = w.Write([]byte(`{"cards":[],"cursor":{"total":0}}`))
	})
	c := client(srv, rec)
	if err := c.Ping(context.Background(), APIContent); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ListCards(context.Background(), CardsCursor{}); err != nil {
		t.Fatal(err)
	}
	if got[0].Header.Get("Authorization") != "tok" || got[0].Header.Get("Content-Type") != "" || got[0].Method != http.MethodGet || bodies[0] != "" {
		t.Fatalf("ping request: %v %q", got[0].Header, bodies[0])
	}
	if got[1].Header.Get("Content-Type") != "application/json" || got[1].Method != http.MethodPost ||
		bodies[1] != `{"settings":{"cursor":{"limit":100},"filter":{"withPhoto":-1}}}` {
		t.Fatalf("cards request: %v %q", got[1].Header, bodies[1])
	}
}

func TestDecodeAndPingStatusErrors(t *testing.T) {
	rec := &recorder{}
	srv := serve(t, rec, func(_ int32, w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ping" {
			_, _ = w.Write([]byte(`{"Status":"DOWN"}`))
			return
		}
		_, _ = w.Write([]byte(`not json`))
	})
	c := client(srv, rec)
	if err := c.Ping(context.Background(), APIContent); err == nil || err.Error() != `wb: api unavailable: ping status "DOWN"` {
		t.Fatalf("ping: %v", err)
	}
	if _, err := c.SellerInfo(context.Background()); err == nil || !strings.HasPrefix(err.Error(), "wb: decode /api/v1/seller-info: ") {
		t.Fatalf("seller info: %v", err)
	}
	if rec.requests.Load() != 2 {
		t.Fatalf("decode errors must not be retried: %d", rec.requests.Load())
	}
}

func TestSandboxHosts(t *testing.T) {
	c := NewClient(nil, "tok", true)
	if c.hosts[APIContent] != "https://content-api-sandbox.wildberries.ru" || c.hosts[APICommon] != "https://common-api.wildberries.ru" {
		t.Fatalf("hosts = %v", c.hosts)
	}
}

func equal(a, b []time.Duration) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func io_copy(dst *strings.Builder, r *http.Request) (int64, error) {
	buf := make([]byte, 4096)
	var n int64
	for {
		k, err := r.Body.Read(buf)
		dst.Write(buf[:k])
		n += int64(k)
		if err != nil {
			return n, nil
		}
	}
}

// Долгую паузу клиент не пережидает: отдаёт её вызывающему сразу, без повторов.
func TestLongRateLimitIsReturned(t *testing.T) {
	rec := &recorder{}
	srv := serve(t, rec, func(_ int32, w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Ratelimit-Retry", "705")
		w.WriteHeader(http.StatusTooManyRequests)
	})
	err := client(srv, rec).Ping(context.Background(), APIFeedbacks)
	var limit *RateLimitError
	if !errors.As(err, &limit) || limit.RetryAfter() != 705*time.Second || !errors.Is(err, ErrRateLimited) {
		t.Fatalf("err = %v", err)
	}
	if rec.requests.Load() != 1 || len(rec.slept) != 0 {
		t.Fatalf("запросов %d, пауз %v", rec.requests.Load(), rec.slept)
	}
}
