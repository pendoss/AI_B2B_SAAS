//go:build integration

package worker

// Защитный тест раннера: что происходит с задачей при успехе, временной и
// постоянной ошибке, панике и неизвестном типе.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/jobs"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/tasks"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/testdb"
)

var errFatal = errors.New("fatal")

func TestRunOne(t *testing.T) {
	ctx := context.Background()
	pdb := testdb.Open(t)
	q := jobs.New(pdb)
	ws := uuid.Must(uuid.NewV7())
	if _, err := pdb.Pool.Exec(ctx, `INSERT INTO workspaces (id, name) VALUES ($1, 'x')`, ws); err != nil {
		t.Fatal(err)
	}
	var gotArgs string
	r := &Runner{
		DB: pdb, Jobs: q, ID: "test",
		IsPermanent: func(err error) bool { return errors.Is(err, errFatal) },
		Handlers: map[string]Handler{
			"ok":    func(_ context.Context, j jobs.Job) error { gotArgs = string(j.Args); return nil },
			"temp":  func(context.Context, jobs.Job) error { return errors.New("try later") },
			"fatal": func(context.Context, jobs.Job) error { return errFatal },
			"panic": func(context.Context, jobs.Job) error { panic("boom") },
		},
	}
	status := func(kind string) (st string, attempts int, lastErr string, delay time.Duration) {
		t.Helper()
		var secs float64
		err := pdb.Pool.QueryRow(ctx, `SELECT status, attempts, COALESCE(last_error, ''), EXTRACT(EPOCH FROM run_at - now())
			FROM jobs WHERE kind = $1`, kind).Scan(&st, &attempts, &lastErr, &secs)
		if err != nil {
			t.Fatal(err)
		}
		return st, attempts, lastErr, time.Duration(secs) * time.Second
	}

	for _, kind := range []string{"ok", "temp", "fatal", "panic", "unknown"} {
		if _, err := q.Enqueue(ctx, kind, ws, map[string]string{"k": kind}, ""); err != nil {
			t.Fatal(err)
		}
		if !r.runOne(ctx) {
			t.Fatalf("%s: runOne returned false", kind)
		}
	}
	if r.runOne(ctx) {
		t.Fatal("empty queue must return false")
	}

	if st, _, _, _ := status("ok"); st != "done" || gotArgs != `{"k": "ok"}` {
		t.Fatalf("ok: %s %s", st, gotArgs)
	}
	if st, n, e, d := status("temp"); st != "queued" || n != 1 || e != "try later" || d < 25*time.Second || d > 31*time.Second {
		t.Fatalf("temp: %s %d %q %v", st, n, e, d)
	}
	if st, _, e, _ := status("fatal"); st != "failed" || e != "fatal" {
		t.Fatalf("fatal: %s %q", st, e)
	}
	if st, _, e, _ := status("panic"); st != "queued" || e != "panic: boom" {
		t.Fatalf("panic: %s %q", st, e)
	}
	if st, _, e, _ := status("unknown"); st != "failed" || e != `unknown job kind "unknown"` {
		t.Fatalf("unknown: %s %q", st, e)
	}
}

func TestLastAttemptFails(t *testing.T) {
	ctx := context.Background()
	pdb := testdb.Open(t)
	q := jobs.New(pdb)
	ws := uuid.Must(uuid.NewV7())
	if _, err := pdb.Pool.Exec(ctx, `INSERT INTO workspaces (id, name) VALUES ($1, 'x')`, ws); err != nil {
		t.Fatal(err)
	}
	if _, err := q.Enqueue(ctx, "temp", ws, nil, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := pdb.Pool.Exec(ctx, `UPDATE jobs SET attempts = max_attempts - 1`); err != nil {
		t.Fatal(err)
	}
	r := &Runner{DB: pdb, Jobs: q, ID: "test", Handlers: map[string]Handler{
		"temp": func(context.Context, jobs.Job) error { return errors.New("still down") },
	}}
	r.runOne(ctx)
	var st string
	_ = pdb.Pool.QueryRow(ctx, `SELECT status FROM jobs`).Scan(&st)
	if st != "failed" {
		t.Fatalf("status = %s", st)
	}
}

func TestBackoff(t *testing.T) {
	want := map[int]time.Duration{1: 30 * time.Second, 2: time.Minute, 3: 2 * time.Minute, 6: 16 * time.Minute, 7: 30 * time.Minute, 20: 30 * time.Minute}
	for attempt, d := range want {
		if got := backoff(attempt); got != d {
			t.Errorf("backoff(%d) = %v, want %v", attempt, got, d)
		}
	}
}

func TestBadArgsFailWithoutRetry(t *testing.T) {
	ctx := context.Background()
	pdb := testdb.Open(t)
	q := jobs.New(pdb)
	ws := uuid.Must(uuid.NewV7())
	if _, err := pdb.Pool.Exec(ctx, `INSERT INTO workspaces (id, name) VALUES ($1, 'x')`, ws); err != nil {
		t.Fatal(err)
	}
	if _, err := q.Enqueue(ctx, "import_cards", ws, []int{1}, ""); err != nil {
		t.Fatal(err)
	}
	r := &Runner{DB: pdb, Jobs: q, ID: "test", Handlers: Handlers(
		On(func(context.Context, jobs.Job, tasks.ImportCards) error { t.Fatal("must not run"); return nil }),
	)}
	r.runOne(ctx)
	var st string
	_ = pdb.Pool.QueryRow(ctx, `SELECT status FROM jobs`).Scan(&st)
	if st != "failed" {
		t.Fatalf("status = %s", st)
	}
}

// Отложенная задача ждёт в очереди и попытку не тратит.
func TestPostpone(t *testing.T) {
	ctx := context.Background()
	pdb := testdb.Open(t)
	q := jobs.New(pdb)
	ws := uuid.Must(uuid.NewV7())
	if _, err := pdb.Pool.Exec(ctx, `INSERT INTO workspaces (id, name) VALUES ($1, 'x')`, ws); err != nil {
		t.Fatal(err)
	}
	if _, err := q.Enqueue(ctx, "limited", ws, nil, "k"); err != nil {
		t.Fatal(err)
	}
	r := &Runner{DB: pdb, Jobs: q, ID: "test", Handlers: map[string]Handler{
		"limited": func(context.Context, jobs.Job) error { return errLimited{} },
	}}
	if !r.runOne(ctx) || r.runOne(ctx) {
		t.Fatal("задача должна выполниться один раз и уйти в ожидание")
	}
	var st string
	var attempts int
	var wait float64
	if err := pdb.Pool.QueryRow(ctx, `SELECT status, attempts, EXTRACT(EPOCH FROM run_at - now()) FROM jobs`).Scan(&st, &attempts, &wait); err != nil {
		t.Fatal(err)
	}
	if st != "queued" || attempts != 0 || wait < 700 || wait > 722 {
		t.Fatalf("%s, попыток %d, через %v с", st, attempts, wait)
	}
}
