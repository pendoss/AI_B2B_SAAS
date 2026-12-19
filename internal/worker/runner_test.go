package worker

// Раннер зависит от порта Queue, поэтому решение «завершить, повторить или
// провалить» проверяется без Postgres. Очередь подменена макетом: он отдает
// одну задачу и записывает, что раннер с ней сделал.

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/jobs"
)

type queueCall struct {
	op    string // complete | retry | postpone | fail
	id    uuid.UUID
	delay time.Duration
	cause string
}

// mockQueue — очередь в памяти с записью вызовов.
type mockQueue struct {
	ready    []jobs.Job
	claimErr error
	calls    []queueCall
	stale    time.Duration
	worker   string
}

func (q *mockQueue) Claim(_ context.Context, workerID string, staleAfter time.Duration) (jobs.Job, bool, error) {
	q.worker, q.stale = workerID, staleAfter
	if q.claimErr != nil {
		return jobs.Job{}, false, q.claimErr
	}
	if len(q.ready) == 0 {
		return jobs.Job{}, false, nil
	}
	j := q.ready[0]
	q.ready = q.ready[1:]
	return j, true, nil
}

func (q *mockQueue) Complete(_ context.Context, id uuid.UUID) error {
	q.calls = append(q.calls, queueCall{op: "complete", id: id})
	return nil
}

func (q *mockQueue) Retry(_ context.Context, j jobs.Job, delay time.Duration, cause error) error {
	q.calls = append(q.calls, queueCall{op: "retry", id: j.ID, delay: delay, cause: cause.Error()})
	return nil
}

func (q *mockQueue) Postpone(_ context.Context, id uuid.UUID, delay time.Duration, cause error) error {
	q.calls = append(q.calls, queueCall{op: "postpone", id: id, delay: delay, cause: cause.Error()})
	return nil
}

func (q *mockQueue) Fail(_ context.Context, id uuid.UUID, cause error) error {
	q.calls = append(q.calls, queueCall{op: "fail", id: id, cause: cause.Error()})
	return nil
}

var errRevoked = errors.New("token revoked")

// errLimited — внешний сервис просит зайти позже.
type errLimited struct{}

func (errLimited) Error() string             { return "limited" }
func (errLimited) RetryAfter() time.Duration { return 12 * time.Minute }

func TestRunOneDecisions(t *testing.T) {
	id := uuid.Must(uuid.NewV7())
	handlers := map[string]Handler{
		"ok":      func(context.Context, jobs.Job) error { return nil },
		"temp":    func(context.Context, jobs.Job) error { return errors.New("wb is down") },
		"revoked": func(context.Context, jobs.Job) error { return errRevoked },
		"limited": func(context.Context, jobs.Job) error { return fmt.Errorf("wrapped: %w", errLimited{}) },
		"badargs": func(context.Context, jobs.Job) error { return ErrBadArgs },
		"panic":   func(context.Context, jobs.Job) error { panic("boom") },
	}
	cases := []struct {
		name string
		job  jobs.Job
		want queueCall
	}{
		{"успех завершает задачу", jobs.Job{Kind: "ok", Attempts: 1, MaxAttempts: 5},
			queueCall{op: "complete"}},
		{"временная ошибка: повтор через 30 с", jobs.Job{Kind: "temp", Attempts: 1, MaxAttempts: 5},
			queueCall{op: "retry", delay: 30 * time.Second, cause: "wb is down"}},
		{"третья попытка: повтор через 2 мин", jobs.Job{Kind: "temp", Attempts: 3, MaxAttempts: 5},
			queueCall{op: "retry", delay: 2 * time.Minute, cause: "wb is down"}},
		{"последняя попытка проваливает задачу", jobs.Job{Kind: "temp", Attempts: 5, MaxAttempts: 5},
			queueCall{op: "fail", cause: "wb is down"}},
		{"просят зайти позже: задача откладывается", jobs.Job{Kind: "limited", Attempts: 1, MaxAttempts: 5},
			queueCall{op: "postpone", delay: 12 * time.Minute, cause: "wrapped: limited"}},
		{"просят зайти позже на последней попытке — не провал", jobs.Job{Kind: "limited", Attempts: 5, MaxAttempts: 5},
			queueCall{op: "postpone", delay: 12 * time.Minute, cause: "wrapped: limited"}},
		{"постоянная ошибка не повторяется", jobs.Job{Kind: "revoked", Attempts: 1, MaxAttempts: 5},
			queueCall{op: "fail", cause: "token revoked"}},
		{"битые аргументы не повторяются", jobs.Job{Kind: "badargs", Attempts: 1, MaxAttempts: 5},
			queueCall{op: "fail", cause: ErrBadArgs.Error()}},
		{"паника обработчика не роняет воркер", jobs.Job{Kind: "panic", Attempts: 1, MaxAttempts: 5},
			queueCall{op: "retry", delay: 30 * time.Second, cause: "panic: boom"}},
		{"неизвестный вид задачи", jobs.Job{Kind: "nope", Attempts: 1, MaxAttempts: 5},
			queueCall{op: "fail", cause: `unknown job kind "nope"`}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.job.ID = id
			q := &mockQueue{ready: []jobs.Job{c.job}}
			r := &Runner{Jobs: q, ID: "w1", Stale: time.Minute, Handlers: handlers,
				IsPermanent: func(err error) bool { return errors.Is(err, errRevoked) }}
			if !r.runOne(context.Background()) {
				t.Fatal("runOne = false, задача была")
			}
			c.want.id = id
			if len(q.calls) != 1 || q.calls[0] != c.want {
				t.Fatalf("calls = %+v, want %+v", q.calls, c.want)
			}
			if q.worker != "w1" || q.stale != time.Minute {
				t.Fatalf("claim(%q, %v)", q.worker, q.stale)
			}
		})
	}
}

func TestRunOneWithoutWork(t *testing.T) {
	q := &mockQueue{}
	r := &Runner{Jobs: q, Handlers: map[string]Handler{}}
	if r.runOne(context.Background()) {
		t.Fatal("пустая очередь: runOne должен вернуть false")
	}
	q.claimErr = errors.New("db down")
	if r.runOne(context.Background()) {
		t.Fatal("ошибка очереди: runOne должен вернуть false")
	}
	if len(q.calls) != 0 {
		t.Fatalf("calls = %+v", q.calls)
	}
}

// Раннер разбирает очередь до конца, одна упавшая задача не мешает следующим.
func TestRunOneDrainsQueue(t *testing.T) {
	var done []string
	q := &mockQueue{ready: []jobs.Job{
		{ID: uuid.Must(uuid.NewV7()), Kind: "a", Attempts: 1, MaxAttempts: 5},
		{ID: uuid.Must(uuid.NewV7()), Kind: "bad", Attempts: 1, MaxAttempts: 5},
		{ID: uuid.Must(uuid.NewV7()), Kind: "a", Attempts: 1, MaxAttempts: 5},
	}}
	r := &Runner{Jobs: q, Handlers: map[string]Handler{
		"a":   func(_ context.Context, j jobs.Job) error { done = append(done, j.Kind); return nil },
		"bad": func(context.Context, jobs.Job) error { panic("boom") },
	}}
	n := 0
	for r.runOne(context.Background()) {
		n++
	}
	if n != 3 || len(done) != 2 {
		t.Fatalf("выполнено %d, успешно %d", n, len(done))
	}
	ops := []string{q.calls[0].op, q.calls[1].op, q.calls[2].op}
	if ops[0] != "complete" || ops[1] != "retry" || ops[2] != "complete" {
		t.Fatalf("ops = %v", ops)
	}
}

// Границы паузы между попытками: 30 с, удвоение, потолок 30 минут.
func TestBackoffBounds(t *testing.T) {
	cases := map[int]time.Duration{
		1: 30 * time.Second, 2: time.Minute, 3: 2 * time.Minute, 4: 4 * time.Minute, 5: 8 * time.Minute,
		6: 16 * time.Minute, 7: 30 * time.Minute, 8: 30 * time.Minute, 50: 30 * time.Minute,
	}
	for attempt, want := range cases {
		if got := backoff(attempt); got != want {
			t.Errorf("backoff(%d) = %v, want %v", attempt, got, want)
		}
	}
}

// OnFailed вызывается только когда повторов больше не будет.
func TestOnFailedOnlyForFinalFailure(t *testing.T) {
	id := uuid.Must(uuid.NewV7())
	handlers := map[string]Handler{
		"ok":   func(context.Context, jobs.Job) error { return nil },
		"temp": func(context.Context, jobs.Job) error { return errors.New("wb is down") },
	}
	cases := []struct {
		name string
		job  jobs.Job
		want bool
	}{
		{"успех", jobs.Job{Kind: "ok", Attempts: 1, MaxAttempts: 5}, false},
		{"будет повтор", jobs.Job{Kind: "temp", Attempts: 4, MaxAttempts: 5}, false},
		{"последняя попытка", jobs.Job{Kind: "temp", Attempts: 5, MaxAttempts: 5}, true},
	}
	for _, c := range cases {
		c.job.ID = id
		var failed []jobs.Job
		var cause error
		r := &Runner{Jobs: &mockQueue{ready: []jobs.Job{c.job}}, Handlers: handlers,
			OnFailed: func(_ context.Context, j jobs.Job, err error) { failed, cause = append(failed, j), err }}
		r.runOne(context.Background())
		if got := len(failed) == 1; got != c.want {
			t.Errorf("%s: OnFailed вызван %d раз", c.name, len(failed))
		}
		if c.want && (failed[0].ID != id || cause == nil || cause.Error() != "wb is down") {
			t.Errorf("%s: job = %+v, cause = %v", c.name, failed[0], cause)
		}
	}
}
