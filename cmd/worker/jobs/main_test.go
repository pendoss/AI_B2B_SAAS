package main

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/jobs"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/tasks"
)

type fakeImport struct{ imported, reviews, abandoned uuid.UUID }

func (f *fakeImport) ImportCards(_ context.Context, _, _, conn uuid.UUID) error {
	f.imported = conn
	return nil
}
func (f *fakeImport) ImportReviews(_ context.Context, _, _, conn uuid.UUID) error {
	f.reviews = conn
	return nil
}

type fakeQueue struct {
	kind, key string
	ws        uuid.UUID
}

func (f *fakeQueue) Enqueue(_ context.Context, kind string, ws uuid.UUID, _ any, key string) (bool, error) {
	f.kind, f.ws, f.key = kind, ws, key
	return true, nil
}
func (f *fakeImport) Abandon(_ context.Context, job uuid.UUID) error { f.abandoned = job; return nil }

type fakePublish struct{ ws, site uuid.UUID }

func (f *fakePublish) Publish(_ context.Context, ws, site uuid.UUID) (int, error) {
	f.ws, f.site = ws, site
	return 1, nil
}

// Связь «вид задачи → обработчик» и «окончательный провал → что закрыть» — в одном месте.
func TestRoutes(t *testing.T) {
	ctx := context.Background()
	imp, pub, q := &fakeImport{}, &fakePublish{}, &fakeQueue{}
	handlers, onFailed := routes(imp, pub, q)
	ws, site, conn := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())

	args, _ := json.Marshal(tasks.PublishSite{SiteID: site})
	if err := handlers["publish_site"](ctx, jobs.Job{Kind: "publish_site", WorkspaceID: ws, Args: args}); err != nil || pub.ws != ws || pub.site != site {
		t.Fatalf("publish: %v %+v", err, pub)
	}
	args, _ = json.Marshal(tasks.ImportCards{ConnectionID: conn})
	if err := handlers["import_cards"](ctx, jobs.Job{Kind: "import_cards", WorkspaceID: ws, Args: args}); err != nil || imp.imported != conn {
		t.Fatalf("import: %v %+v", err, imp)
	}
	// После карточек ставится импорт отзывов того же подключения.
	if q.kind != "import_reviews" || q.ws != ws || q.key != "import_reviews:"+conn.String() {
		t.Fatalf("queued = %+v", q)
	}
	// Продавец обновляет только карточки — отзывы не ставятся.
	*q = fakeQueue{}
	args, _ = json.Marshal(tasks.ImportCards{ConnectionID: conn, SkipReviews: true})
	if err := handlers["import_cards"](ctx, jobs.Job{Kind: "import_cards", WorkspaceID: ws, Args: args}); err != nil || q.kind != "" {
		t.Fatalf("cards only: %v %+v", err, q)
	}
	args, _ = json.Marshal(tasks.ImportReviews{ConnectionID: conn})
	if err := handlers["import_reviews"](ctx, jobs.Job{Kind: "import_reviews", Args: args}); err != nil || imp.reviews != conn {
		t.Fatalf("reviews: %v %+v", err, imp)
	}

	// Провал публикации ничего не закрывает у импорта; провал импорта закрывает прогон.
	job := uuid.Must(uuid.NewV7())
	onFailed(ctx, jobs.Job{ID: job, Kind: "publish_site"}, errors.New("boom"))
	if imp.abandoned != uuid.Nil {
		t.Fatal("провал публикации закрыл прогон импорта")
	}
	onFailed(ctx, jobs.Job{ID: job, Kind: "import_cards"}, errors.New("boom"))
	if imp.abandoned != job {
		t.Fatalf("abandoned = %v", imp.abandoned)
	}
	reviewsJob := uuid.Must(uuid.NewV7())
	onFailed(ctx, jobs.Job{ID: reviewsJob, Kind: "import_reviews"}, errors.New("boom"))
	if imp.abandoned != reviewsJob {
		t.Fatalf("reviews abandoned = %v", imp.abandoned)
	}
}
