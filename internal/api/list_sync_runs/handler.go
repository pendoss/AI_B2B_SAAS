// Package list_sync_runs — GET /v1/sync/runs: последние импорты.
package list_sync_runs

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
)

// RunLister — последние прогоны импорта (реализация — repository/catalog.Repo).
type RunLister interface {
	RecentRuns(ctx context.Context, workspaceID uuid.UUID, limit int) ([]catalog.SyncRun, error)
}

type Handler struct{ repo RunLister }

func New(repo RunLister) *Handler { return &Handler{repo: repo} }

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
	ws, ok := auth.WorkspaceID(r.Context())
	if !ok {
		problem.Unauthorized(w)
		return
	}
	runs, err := h.repo.RecentRuns(r.Context(), ws, 10)
	if err != nil {
		log.L().Error(r.Context(), "list sync runs", "err", err)
		problem.Internal(w)
		return
	}
	items := make([]api.SyncRun, 0, len(runs))
	for _, s := range runs {
		items = append(items, api.SyncRun{
			Id: s.ID, Kind: api.SyncRunKind(s.Kind), Status: api.SyncRunStatus(s.Status),
			StartedAt: s.StartedAt, FinishedAt: s.FinishedAt,
			NextAt: s.NextAt,
			Added:  s.Added, Updated: s.Updated, Archived: s.Archived, Failed: s.Failed,
		})
	}
	problem.JSON(w, http.StatusOK, map[string]any{"items": items})
}
