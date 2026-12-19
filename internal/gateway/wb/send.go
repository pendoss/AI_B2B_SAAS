package wb

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// call — один вызов API: куда и с каким телом.
type call struct {
	api    API
	method string
	path   string
	body   []byte // nil — без тела
}

// sender отправляет вызов и возвращает тело успешного ответа. Реализации
// оборачивают друг друга (паттерн «Декоратор»): retrying → limited → httpSender.
type sender interface {
	send(ctx context.Context, c call) ([]byte, error)
}

// httpSender — одна попытка: запрос к WB и разбор статуса ответа.
type httpSender struct {
	http  *http.Client
	token string
	hosts Hosts
}

func (s httpSender) send(ctx context.Context, c call) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, c.method, s.hosts[c.api]+c.path, bytes.NewReader(c.body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", s.token)
	if c.body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := s.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, retryable(fmt.Errorf("%w: %v", ErrUnavailable, err), 0)
	}
	data, readErr := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	resp.Body.Close()
	switch code := resp.StatusCode; {
	case code == http.StatusUnauthorized:
		return nil, ErrUnauthorized
	case code == http.StatusForbidden:
		return nil, ErrForbidden
	case code == http.StatusTooManyRequests:
		return nil, retryable(ErrRateLimited, retryAfter(resp.Header))
	case code >= 500:
		return nil, retryable(fmt.Errorf("%w: status %d", ErrUnavailable, code), 0)
	case code >= 400:
		return nil, fmt.Errorf("wb: %s %s: status %d: %s", c.method, c.path, code, truncate(data, 300))
	}
	if readErr != nil {
		return nil, fmt.Errorf("%w: read body: %v", ErrUnavailable, readErr)
	}
	return data, nil
}

// limited — декоратор: перед каждой попыткой выдерживает интервал до предыдущего
// запроса к тому же API.
type limited struct {
	next    sender
	limiter *limiter
}

func (s limited) send(ctx context.Context, c call) ([]byte, error) {
	if err := s.limiter.wait(ctx, c.api); err != nil {
		return nil, err
	}
	return s.next.send(ctx, c)
}

// Минимальный интервал между запросами — по документации WB:
// контент 100/мин (600 мс), отзывы 3/с.
var intervals = map[API]time.Duration{
	APIContent:   600 * time.Millisecond,
	APIFeedbacks: 340 * time.Millisecond,
	APICommon:    1 * time.Second,
}

type limiter struct {
	sleep func(context.Context, time.Duration) error

	mu   sync.Mutex
	next map[API]time.Time
}

func newLimiter(sleep func(context.Context, time.Duration) error) *limiter {
	return &limiter{sleep: sleep, next: map[API]time.Time{}}
}

func (l *limiter) wait(ctx context.Context, api API) error {
	l.mu.Lock()
	now := time.Now()
	at := l.next[api]
	if at.Before(now) {
		at = now
	}
	l.next[api] = at.Add(intervals[api])
	l.mu.Unlock()
	return l.sleep(ctx, time.Until(at))
}

func truncate(b []byte, n int) string {
	if len(b) > n {
		return string(b[:n]) + "…"
	}
	return string(b)
}
