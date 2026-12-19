package wb

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestExponential(t *testing.T) {
	r := Exponential{Base: time.Second, MaxRetries: 4}.Start()
	var got []time.Duration
	for _, hint := range []time.Duration{0, 0, 5 * time.Second, 0, 0} {
		d, ok := r.Next(hint)
		if !ok {
			break
		}
		got = append(got, d)
	}
	// подсказка сервера не двигает шаг бэкоффа; пятой паузы нет — попытки кончились
	if !equal(got, []time.Duration{time.Second, 2 * time.Second, 5 * time.Second, 4 * time.Second}) {
		t.Fatalf("waits = %v", got)
	}
	// у каждого вызова свой счётчик
	if d, ok := (Exponential{Base: time.Second, MaxRetries: 4}).Start().Next(0); !ok || d != time.Second {
		t.Fatalf("fresh retrier = %v %v", d, ok)
	}
}

type noRetry struct{}

func (noRetry) Start() Retrier { return noRetry{} }
func (noRetry) Next(time.Duration) (time.Duration, bool) {
	return 0, false
}

func TestCustomRetryPolicy(t *testing.T) {
	rec := &recorder{}
	srv := serve(t, rec, func(_ int32, w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	err := client(srv, rec, WithRetryPolicy(noRetry{})).Ping(context.Background(), APIContent)
	if !errors.Is(err, ErrUnavailable) || rec.requests.Load() != 1 {
		t.Fatalf("err = %v, requests = %d", err, rec.requests.Load())
	}
}

func TestFactory(t *testing.T) {
	rec := &recorder{}
	var auth []string
	srv := serve(t, rec, func(_ int32, w http.ResponseWriter, r *http.Request) {
		auth = append(auth, r.Header.Get("Authorization"))
		_, _ = w.Write([]byte(`{"Status":"OK"}`))
	})
	f := NewFactory(srv.Client(), WithHosts(Hosts{APIContent: srv.URL}), withSleep(rec.sleep))
	for _, tok := range []string{"seller-a", "seller-b"} {
		if err := f.New(tok, false).Ping(context.Background(), APIContent); err != nil {
			t.Fatal(err)
		}
	}
	if len(auth) != 2 || auth[0] != "seller-a" || auth[1] != "seller-b" {
		t.Fatalf("auth = %v", auth)
	}
	if c := NewFactory(nil).New("t", true); c.hosts[APIContent] != DefaultHosts(true)[APIContent] {
		t.Fatalf("sandbox hosts = %v", c.hosts)
	}
}
