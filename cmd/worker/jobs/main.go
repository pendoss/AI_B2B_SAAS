// Command worker-jobs — фоновые задачи wbsite: импорт карточек и отзывов WB, публикация
// витрины (дальше — зеркалирование фото). /metrics — на METRICS_PORT (obs.Init).
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/db"
	"git.k.larek.tech/larek-tech/platform/go/dotenv"
	"git.k.larek.tech/larek-tech/platform/go/obs"
	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/gateway/wb"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/jobs"
	pubrepo "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/publishing"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/tasks"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/tokens"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/importer"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/publishing"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/worker"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	_ = dotenv.Load()
	shutdown, err := obs.Init(ctx, obs.Config{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "obs init:", err)
		os.Exit(1)
	}
	defer shutdown(context.Background())

	pdb, err := db.Open(ctx, db.FromEnv("db"))
	if err != nil {
		log.L().Error(ctx, "db open", "err", err)
		os.Exit(1)
	}
	defer pdb.Close()
	closeVault, err := tokens.Init(ctx, pdb)
	if err != nil {
		log.L().Error(ctx, "vault init", "err", err)
		os.Exit(1)
	}
	defer closeVault()

	wbClients := wb.NewFactory(obs.HTTPClient())
	imp := &importer.Importer{DB: pdb, Catalog: catalog.New(pdb), Tokens: tokens.Store{},
		NewWB:        func(token string, sandbox bool) importer.CardLister { return wbClients.New(token, sandbox) },
		NewReviewsWB: func(token string, sandbox bool) importer.ReviewLister { return wbClients.New(token, sandbox) }}
	pub := &publishing.Service{Tx: pdb, Repo: pubrepo.New(pdb), Jobs: jobs.New(pdb)}
	r := &worker.Runner{
		DB: pdb, Jobs: jobs.New(pdb), ID: os.Getenv("HOSTNAME"),
		IsPermanent: func(err error) bool {
			return errors.Is(err, importer.ErrPermanent) || errors.Is(err, publishing.ErrPermanent)
		},
	}
	r.Handlers, r.OnFailed = routes(imp, pub, jobs.New(pdb))
	log.L().Info(ctx, "worker started")
	if err := r.Run(ctx); err != nil {
		log.L().Error(ctx, "worker", "err", err)
		os.Exit(1)
	}
	log.L().Info(ctx, "worker stopped")
}

// importJobs, publishJobs — сценарии задач (реализации — importer.Importer, publishing.Service).
type importJobs interface {
	ImportCards(ctx context.Context, jobID, workspaceID, connectionID uuid.UUID) error
	ImportReviews(ctx context.Context, jobID, workspaceID, connectionID uuid.UUID) error
	Abandon(ctx context.Context, jobID uuid.UUID) error
}

// queue — постановка следующей задачи (реализация — repository/jobs.Repo).
type queue interface {
	Enqueue(ctx context.Context, kind string, workspaceID uuid.UUID, args any, uniqueKey string) (bool, error)
}

type publishJobs interface {
	Publish(ctx context.Context, workspaceID, siteID uuid.UUID) (int, error)
}

// routes — какие задачи что выполняют и что делать при окончательном провале.
func routes(imp importJobs, pub publishJobs, q queue) (map[string]worker.Handler, func(context.Context, jobs.Job, error)) {
	abandon := func(ctx context.Context, j jobs.Job, _ error) {
		if err := imp.Abandon(ctx, j.ID); err != nil {
			log.L().Error(ctx, "abandon import run", "job_id", j.ID, "err", err)
		}
	}
	handlers := worker.Handlers(
		// После карточек — отзывы: отзыв пишется только к уже импортированному товару.
		worker.On(func(ctx context.Context, j jobs.Job, t tasks.ImportCards) error {
			if err := imp.ImportCards(ctx, j.ID, j.WorkspaceID, t.ConnectionID); err != nil {
				return err
			}
			if t.SkipReviews {
				return nil
			}
			next := tasks.ImportReviews{ConnectionID: t.ConnectionID}
			_, err := q.Enqueue(ctx, next.Kind(), j.WorkspaceID, next, next.UniqueKey())
			return err
		}),
		worker.On(func(ctx context.Context, j jobs.Job, t tasks.ImportReviews) error {
			return imp.ImportReviews(ctx, j.ID, j.WorkspaceID, t.ConnectionID)
		}),
		worker.On(func(ctx context.Context, j jobs.Job, t tasks.PublishSite) error {
			_, err := pub.Publish(ctx, j.WorkspaceID, t.SiteID)
			return err
		}),
	)
	onFailed := worker.Failures(
		// Импорт оставил прогон «идёт» — закрыть его ошибкой.
		worker.OnFail[tasks.ImportCards](abandon),
		worker.OnFail[tasks.ImportReviews](abandon),
		// Публикация — одна транзакция: витрина остаётся на прежней версии, закрывать нечего.
		// Причина — в статусе задачи, её видит продавец; здесь — в логах для разбора.
		worker.OnFail[tasks.PublishSite](func(ctx context.Context, j jobs.Job, cause error) {
			log.L().Error(ctx, "publish failed", "job_id", j.ID, "workspace_id", j.WorkspaceID, "err", cause)
		}),
	)
	return handlers, onFailed
}
