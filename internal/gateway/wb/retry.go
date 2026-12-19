package wb

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"
)

// RetryPolicy — стратегия повторов (паттерн «Стратегия»): решает, повторять ли
// запрос после временной ошибки и сколько ждать. Start вызывается на каждый
// вызов API, поэтому счётчики попыток у разных вызовов не смешиваются.
type RetryPolicy interface {
	Start() Retrier
}

// Retrier — состояние повторов одного вызова.
type Retrier interface {
	// Next — пауза перед следующей попыткой; hint — пауза, которую попросил
	// сервер (X-Ratelimit-Retry), 0 — не просил. ok=false — повторов больше нет.
	Next(hint time.Duration) (wait time.Duration, ok bool)
}

// Exponential — пауза удваивается после каждой паузы по бэкоффу: Base, 2·Base, 4·Base…
// Если сервер попросил свою паузу, ждём её, а шаг бэкоффа не двигается.
type Exponential struct {
	Base       time.Duration
	MaxRetries int
}

func (p Exponential) Start() Retrier { return &exponential{left: p.MaxRetries, next: p.Base} }

type exponential struct {
	left int
	next time.Duration
}

func (r *exponential) Next(hint time.Duration) (time.Duration, bool) {
	if r.left <= 0 {
		return 0, false
	}
	r.left--
	if hint > 0 {
		return hint, true
	}
	d := r.next
	r.next *= 2
	return d, true
}

// retryableError помечает ошибку, после которой запрос можно повторить
// (429, 5xx, сбой сети). Наружу из клиента она не выходит: retrying отдаёт err.
type retryableError struct {
	err  error
	hint time.Duration
}

func (e *retryableError) Error() string { return e.err.Error() }
func (e *retryableError) Unwrap() error { return e.err }

func retryable(err error, hint time.Duration) error { return &retryableError{err: err, hint: hint} }

// maxWait — дольше клиент сам не ждёт: отзывы WB отдаёт по запросу раз в четверть часа.
const maxWait = time.Minute

// RateLimitError — WB просит паузу дольше maxWait; вызывающий откладывает работу на After.
type RateLimitError struct{ After time.Duration }

func (e *RateLimitError) Error() string {
	return ErrRateLimited.Error() + ": retry after " + e.After.String()
}
func (e *RateLimitError) Unwrap() error             { return ErrRateLimited }
func (e *RateLimitError) RetryAfter() time.Duration { return e.After }

// retryAfter — пауза из X-Ratelimit-Retry (секунды); 0 — заголовка нет или он кривой.
func retryAfter(h http.Header) time.Duration {
	if s, err := strconv.Atoi(h.Get("X-Ratelimit-Retry")); err == nil && s > 0 {
		return time.Duration(s) * time.Second
	}
	return 0
}

// fits сообщает, успеем ли подождать d до дедлайна ctx.
func fits(ctx context.Context, d time.Duration) bool {
	dl, ok := ctx.Deadline()
	return !ok || time.Until(dl) > d
}

// retrying — декоратор: повторяет запрос по стратегии, пока ошибка временная.
type retrying struct {
	next   sender
	policy RetryPolicy
	sleep  func(context.Context, time.Duration) error
}

func (s retrying) send(ctx context.Context, c call) ([]byte, error) {
	r := s.policy.Start()
	for {
		data, err := s.next.send(ctx, c)
		var re *retryableError
		if !errors.As(err, &re) {
			return data, err
		}
		if re.hint > maxWait {
			return nil, &RateLimitError{After: re.hint}
		}
		wait, ok := r.Next(re.hint)
		if !ok || !fits(ctx, wait) {
			return nil, re.err
		}
		if err := s.sleep(ctx, wait); err != nil {
			return nil, err
		}
	}
}
