// Package worker забирает задачи из очереди jobs и выполняет их.
package worker

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/db"
	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/jobs"
)

// Handler выполняет задачу; ошибка с Permanent() == true не повторяется.
type Handler func(ctx context.Context, j jobs.Job) error

// Queue — порт очереди задач. Реализация — repository/jobs.Repo.
type Queue interface {
	Claim(ctx context.Context, workerID string, staleAfter time.Duration) (jobs.Job, bool, error)
	Complete(ctx context.Context, id uuid.UUID) error
	Retry(ctx context.Context, j jobs.Job, delay time.Duration, cause error) error
	Postpone(ctx context.Context, id uuid.UUID, delay time.Duration, cause error) error
	Fail(ctx context.Context, id uuid.UUID, cause error) error
}

var _ Queue = (*jobs.Repo)(nil)

type Runner struct {
	DB       *db.DB
	Jobs     Queue
	ID       string
	Handlers map[string]Handler
	// IsPermanent — ошибки, которые повтор не исправит.
	IsPermanent func(error) bool
	// OnFailed вызывается, когда задача провалена окончательно и повторов не будет:
	// обработчик может закрыть то, что задача оставила незавершённым.
	OnFailed func(ctx context.Context, j jobs.Job, cause error)
	Poll     time.Duration
	Stale    time.Duration
}

// Run работает до отмены ctx: просыпается по NOTIFY или раз в Poll.
func (r *Runner) Run(ctx context.Context) error {
	if r.Poll == 0 {
		r.Poll = 5 * time.Second
	}
	if r.Stale == 0 {
		r.Stale = 15 * time.Minute
	}
	if r.ID == "" {
		r.ID = uuid.NewString()
	}
	wake := make(chan struct{}, 1)
	go func() {
		err := r.DB.Listen(ctx, jobs.Channel, func(context.Context, db.Notification) {
			select {
			case wake <- struct{}{}:
			default:
			}
		})
		if err != nil {
			log.L().Error(ctx, "jobs listener stopped", "err", err)
		}
	}()

	for {
		for r.runOne(ctx) {
			if ctx.Err() != nil {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-wake:
		case <-time.After(r.Poll):
		}
	}
}

// runOne выполняет одну задачу; false — очередь пуста или ошибка очереди.
func (r *Runner) runOne(ctx context.Context) bool {
	j, ok, err := r.Jobs.Claim(ctx, r.ID, r.Stale)
	if err != nil {
		if ctx.Err() == nil {
			log.L().Error(ctx, "claim job", "err", err)
		}
		return false
	}
	if !ok {
		return false
	}
	h := r.Handlers[j.Kind]
	if h == nil {
		_ = r.Jobs.Fail(ctx, j.ID, fmt.Errorf("unknown job kind %q", j.Kind))
		return true
	}
	start := time.Now()
	err = safeRun(ctx, h, j)
	var later interface{ RetryAfter() time.Duration } // внешний сервис сам назвал паузу — это не неудачная попытка
	switch {
	case err == nil:
		if err := r.Jobs.Complete(ctx, j.ID); err != nil {
			log.L().Error(ctx, "complete job", "job_id", j.ID, "err", err)
		}
		log.L().Info(ctx, "job done", "kind", j.Kind, "job_id", j.ID, "duration", time.Since(start).String())
	case errors.Is(err, ErrBadArgs), r.IsPermanent != nil && r.IsPermanent(err), j.Attempts >= j.MaxAttempts && !errors.As(err, &later):
		log.L().Error(ctx, "job failed", "kind", j.Kind, "job_id", j.ID, "attempt", j.Attempts, "err", err)
		_ = r.Jobs.Fail(ctx, j.ID, err)
		if r.OnFailed != nil {
			r.OnFailed(ctx, j, err)
		}
	case errors.As(err, &later):
		log.L().Info(ctx, "job postponed", "kind", j.Kind, "job_id", j.ID, "in", later.RetryAfter().String(), "err", err)
		if err := r.Jobs.Postpone(ctx, j.ID, later.RetryAfter(), err); err != nil {
			log.L().Error(ctx, "postpone job", "job_id", j.ID, "err", err)
		}
	default:
		delay := backoff(j.Attempts)
		log.L().Warn(ctx, "job retry", "kind", j.Kind, "job_id", j.ID, "attempt", j.Attempts, "in", delay.String(), "err", err)
		_ = r.Jobs.Retry(ctx, j, delay, err)
	}
	return true
}

func safeRun(ctx context.Context, h Handler, j jobs.Job) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v", p)
		}
	}()
	return h(ctx, j)
}

// backoff: 30s, 1m, 2m, 4m… не больше 30 минут.
func backoff(attempt int) time.Duration {
	d := time.Duration(30*math.Pow(2, float64(attempt-1))) * time.Second
	return min(d, 30*time.Minute)
}
