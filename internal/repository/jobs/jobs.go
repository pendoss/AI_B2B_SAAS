// Package jobs — очередь фоновых задач в Postgres (таблица jobs).
package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.k.larek.tech/larek-tech/platform/go/db"
)

// Channel — NOTIFY-канал: воркер просыпается сразу после постановки задачи.
const Channel = "wbsite_jobs"

type Repo struct{ db *db.DB }

func New(d *db.DB) *Repo { return &Repo{db: d} }

type Job struct {
	ID          uuid.UUID
	Kind        string
	WorkspaceID uuid.UUID
	Args        json.RawMessage
	Attempts    int
	MaxAttempts int
}

// Enqueue ставит задачу. Если активная задача с тем же uniqueKey уже есть —
// ничего не делает и возвращает queued=false. Вызывать можно внутри db.Do.
func (r *Repo) Enqueue(ctx context.Context, kind string, workspaceID uuid.UUID, args any, uniqueKey string) (queued bool, err error) {
	_, queued, err = r.EnqueueID(ctx, kind, workspaceID, args, uniqueKey)
	return queued, err
}

// EnqueueID — то же, что Enqueue, и id задачи: новой или уже активной с тем же uniqueKey
// (uuid.Nil — активная успела закончиться между вставкой и чтением; повторите вызов).
func (r *Repo) EnqueueID(ctx context.Context, kind string, workspaceID uuid.UUID, args any, uniqueKey string) (uuid.UUID, bool, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.Nil, false, err
	}
	b, err := json.Marshal(args)
	if err != nil {
		return uuid.Nil, false, err
	}
	var key any
	if uniqueKey != "" {
		key = uniqueKey
	}
	c := r.db.Conn(ctx)
	_, err = c.Exec(ctx, `-- name: EnqueueJob
		INSERT INTO jobs (id, kind, workspace_id, args, unique_key) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (unique_key) WHERE unique_key IS NOT NULL AND status IN ('queued', 'running') DO NOTHING`,
		id, kind, workspaceID, b, key)
	if err != nil {
		return uuid.Nil, false, err
	}
	var active uuid.UUID
	err = c.QueryRow(ctx, `-- name: JobInserted
		SELECT id FROM jobs WHERE id = $1
		UNION ALL
		SELECT id FROM jobs WHERE unique_key = $2 AND status IN ('queued', 'running')
		LIMIT 1`, id, key).Scan(&active)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, false, nil
	}
	if err != nil || active != id {
		return active, false, err
	}
	// pg_notify внутри транзакции дойдёт до слушателя только после commit.
	if _, err := c.Exec(ctx, `-- name: NotifyJobs
		SELECT pg_notify($1, $2)`, Channel, kind); err != nil {
		return uuid.Nil, false, err
	}
	return id, true, nil
}

// Status — задача для кабинета: вид, состояние и последняя ошибка.
type Status struct {
	ID         uuid.UUID
	Kind       string
	State      string // queued, running, done, failed
	Error      string
	CreatedAt  time.Time
	FinishedAt *time.Time
}

// Status — задача пространства по id; false — нет такой или она чужая.
func (r *Repo) Status(ctx context.Context, workspaceID, id uuid.UUID) (Status, bool, error) {
	var s Status
	err := r.db.Conn(ctx).QueryRow(ctx, `-- name: JobStatus
		SELECT id, kind, status, COALESCE(last_error, ''), created_at, finished_at
		FROM jobs WHERE workspace_id = $1 AND id = $2`, workspaceID, id).
		Scan(&s.ID, &s.Kind, &s.State, &s.Error, &s.CreatedAt, &s.FinishedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Status{}, false, nil
	}
	return s, err == nil, err
}

// Claim забирает одну готовую задачу; ok=false — очередь пуста.
// Зависшие задачи (воркер умер) возвращаются в очередь через staleAfter.
func (r *Repo) Claim(ctx context.Context, workerID string, staleAfter time.Duration) (Job, bool, error) {
	var j Job
	err := r.db.Conn(ctx).QueryRow(ctx, `-- name: ClaimJob
		UPDATE jobs SET status = 'running', attempts = attempts + 1, locked_at = now(), locked_by = $1
		WHERE id = (
			SELECT id FROM jobs
			WHERE (status = 'queued' AND run_at <= now())
			   OR (status = 'running' AND locked_at < now() - $2 * interval '1 second')
			ORDER BY run_at
			LIMIT 1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING id, kind, COALESCE(workspace_id, '00000000-0000-0000-0000-000000000000'), args, attempts, max_attempts`,
		workerID, int64(staleAfter.Seconds())).Scan(&j.ID, &j.Kind, &j.WorkspaceID, &j.Args, &j.Attempts, &j.MaxAttempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return Job{}, false, nil
	}
	return j, err == nil, err
}

func (r *Repo) Complete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Conn(ctx).Exec(ctx, `-- name: CompleteJob
		UPDATE jobs SET status = 'done', finished_at = now(), locked_at = NULL, locked_by = NULL, last_error = NULL WHERE id = $1`, id)
	return err
}

// Retry возвращает задачу в очередь через delay или помечает failed, если попытки кончились.
func (r *Repo) Retry(ctx context.Context, j Job, delay time.Duration, cause error) error {
	msg := cause.Error()
	if len(msg) > 2000 {
		msg = msg[:2000]
	}
	_, err := r.db.Conn(ctx).Exec(ctx, `-- name: RetryJob
		UPDATE jobs SET
			status = CASE WHEN attempts >= max_attempts THEN 'failed' ELSE 'queued' END,
			finished_at = CASE WHEN attempts >= max_attempts THEN now() END,
			run_at = now() + $2 * interval '1 second',
			locked_at = NULL, locked_by = NULL, last_error = $3
		WHERE id = $1`, j.ID, int64(delay.Seconds()), msg)
	return err
}

// Postpone возвращает задачу в очередь через delay; попытка не засчитывается.
func (r *Repo) Postpone(ctx context.Context, id uuid.UUID, delay time.Duration, cause error) error {
	_, err := r.db.Conn(ctx).Exec(ctx, `-- name: PostponeJob
		UPDATE jobs SET status = 'queued', attempts = attempts - 1, run_at = now() + $2 * interval '1 second',
			locked_at = NULL, locked_by = NULL, last_error = $3
		WHERE id = $1`, id, int64(delay.Seconds())+1, cause.Error())
	return err
}

// Fail помечает задачу failed без повторов (ошибка, которую повтор не исправит).
func (r *Repo) Fail(ctx context.Context, id uuid.UUID, cause error) error {
	_, err := r.db.Conn(ctx).Exec(ctx, `-- name: FailJob
		UPDATE jobs SET status = 'failed', finished_at = now(), locked_at = NULL, locked_by = NULL, last_error = $2 WHERE id = $1`,
		id, cause.Error())
	return err
}
