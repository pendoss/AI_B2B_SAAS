-- Очередь фоновых задач на Postgres: импорт, зеркалирование фото, публикация.
-- Задача ставится в той же транзакции, что и данные (db.Do), воркер забирает
-- её через FOR UPDATE SKIP LOCKED. unique_key не даёт поставить вторую такую же
-- задачу, пока первая не завершилась (например, два импорта одного магазина).

-- +goose Up
CREATE TABLE jobs (
    id            uuid PRIMARY KEY,
    kind          text NOT NULL,
    workspace_id  uuid REFERENCES workspaces (id) ON DELETE CASCADE,
    args          jsonb NOT NULL DEFAULT '{}',
    unique_key    text,
    status        text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'running', 'done', 'failed')),
    attempts      integer NOT NULL DEFAULT 0,
    max_attempts  integer NOT NULL DEFAULT 5,
    run_at        timestamptz NOT NULL DEFAULT now(),
    locked_at     timestamptz,
    locked_by     text,
    last_error    text,
    created_at    timestamptz NOT NULL DEFAULT now(),
    finished_at   timestamptz
);
CREATE INDEX jobs_ready_idx ON jobs (run_at) WHERE status = 'queued';
CREATE UNIQUE INDEX jobs_active_unique ON jobs (unique_key) WHERE unique_key IS NOT NULL AND status IN ('queued', 'running');
CREATE INDEX jobs_workspace_idx ON jobs (workspace_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS jobs;
