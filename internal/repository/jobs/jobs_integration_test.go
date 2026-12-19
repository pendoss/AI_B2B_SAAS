//go:build integration

package jobs_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/jobs"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/testdb"
)

func TestQueue(t *testing.T) {
	ctx := context.Background()
	pdb := testdb.Open(t)
	q := jobs.New(pdb)
	ws := uuid.Must(uuid.NewV7())
	if _, err := pdb.Pool.Exec(ctx, `INSERT INTO workspaces (id, name) VALUES ($1, 'x')`, ws); err != nil {
		t.Fatal(err)
	}

	ok, err := q.Enqueue(ctx, "k", ws, map[string]int{"a": 1}, "k:1")
	if err != nil || !ok {
		t.Fatalf("enqueue: %v %v", ok, err)
	}
	if ok, _ := q.Enqueue(ctx, "k", ws, nil, "k:1"); ok {
		t.Fatal("duplicate unique key must be skipped")
	}

	j, ok, err := q.Claim(ctx, "w1", time.Minute)
	if err != nil || !ok || j.Kind != "k" || j.Attempts != 1 || string(j.Args) != `{"a": 1}` {
		t.Fatalf("claim: %+v %v %v", j, ok, err)
	}
	if _, ok, _ := q.Claim(ctx, "w2", time.Minute); ok {
		t.Fatal("running job must not be claimed twice")
	}
	if err := q.Retry(ctx, j, 0, errors.New("boom")); err != nil {
		t.Fatal(err)
	}
	j2, ok, _ := q.Claim(ctx, "w2", time.Minute)
	if !ok || j2.ID != j.ID || j2.Attempts != 2 {
		t.Fatalf("retry claim: %+v", j2)
	}
	if err := q.Complete(ctx, j2.ID); err != nil {
		t.Fatal(err)
	}
	// После завершения тот же unique_key снова можно ставить.
	if ok, _ := q.Enqueue(ctx, "k", ws, nil, "k:1"); !ok {
		t.Fatal("unique key must be free after completion")
	}
}

func TestEnqueueIDAndStatus(t *testing.T) {
	ctx := context.Background()
	pdb := testdb.Open(t)
	q := jobs.New(pdb)
	ws, other := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	for _, id := range []uuid.UUID{ws, other} {
		if _, err := pdb.Pool.Exec(ctx, `INSERT INTO workspaces (id, name) VALUES ($1, 'x')`, id); err != nil {
			t.Fatal(err)
		}
	}

	id, queued, err := q.EnqueueID(ctx, "publish_site", ws, map[string]string{"siteId": "s"}, "publish_site:s")
	if err != nil || !queued || id == uuid.Nil {
		t.Fatalf("first: %v %v %v", id, queued, err)
	}
	// Пока задача активна, повтор отдаёт её же id.
	again, queued, err := q.EnqueueID(ctx, "publish_site", ws, nil, "publish_site:s")
	if err != nil || queued || again != id {
		t.Fatalf("repeat: %v %v %v", again, queued, err)
	}
	// Без ключа уникальности — всегда новая задача.
	free, queued, _ := q.EnqueueID(ctx, "k", ws, nil, "")
	if !queued || free == id {
		t.Fatalf("no key: %v %v", free, queued)
	}

	s, ok, err := q.Status(ctx, ws, id)
	if err != nil || !ok || s.Kind != "publish_site" || s.State != "queued" || s.FinishedAt != nil || s.CreatedAt.IsZero() {
		t.Fatalf("status: %+v %v %v", s, ok, err)
	}
	if _, ok, _ := q.Status(ctx, other, id); ok {
		t.Fatal("чужая задача видна")
	}
	if err := q.Fail(ctx, id, errors.New("нет видимых товаров")); err != nil {
		t.Fatal(err)
	}
	if s, _, _ := q.Status(ctx, ws, id); s.State != "failed" || s.Error != "нет видимых товаров" || s.FinishedAt == nil {
		t.Fatalf("failed status: %+v", s)
	}
	// Провал освобождает ключ: следующая публикация — новая задача.
	if next, queued, _ := q.EnqueueID(ctx, "publish_site", ws, nil, "publish_site:s"); !queued || next == id {
		t.Fatalf("after fail: %v %v", next, queued)
	}
}
