// Package list_site_versions — GET /v1/site/versions: версии витрины, новые первыми.
package list_site_versions

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/siteview"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/publishing"
)

// Versions — версии витрины (реализация — usecase/publishing.Service).
type Versions interface {
	Versions(ctx context.Context, workspaceID uuid.UUID) ([]publishing.Version, error)
}

type Handler struct{ svc Versions }

func New(svc Versions) *Handler { return &Handler{svc: svc} }

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
	ws, ok := auth.WorkspaceID(r.Context())
	if !ok {
		problem.Unauthorized(w)
		return
	}
	list, err := h.svc.Versions(r.Context(), ws)
	if err != nil {
		log.L().Error(r.Context(), "list versions", "err", err)
		problem.Internal(w)
		return
	}
	items := make([]api.SiteVersion, 0, len(list))
	for _, v := range list {
		items = append(items, siteview.Version(v))
	}
	problem.JSON(w, http.StatusOK, map[string]any{"items": items})
}
