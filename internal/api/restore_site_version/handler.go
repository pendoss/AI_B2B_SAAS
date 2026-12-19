// Package restore_site_version — POST /v1/site/versions/{number}/restore: откат без новой версии.
package restore_site_version

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/siteview"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/sites"
	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/publishing"
)

// Restorer — откат (реализация — usecase/publishing.Service).
type Restorer interface {
	Restore(ctx context.Context, workspaceID uuid.UUID, number int) error
}

// Sites — витрина после отката (реализация — usecase/sites.Service).
type Sites interface {
	Site(ctx context.Context, workspaceID uuid.UUID) (sites.Site, error)
}

type Handler struct {
	svc   Restorer
	sites Sites
	base  string
}

func New(svc Restorer, s Sites, storefrontBase string) *Handler {
	return &Handler{svc: svc, sites: s, base: storefrontBase}
}

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request, number int) {
	ws, ok := auth.WorkspaceID(r.Context())
	if !ok {
		problem.Unauthorized(w)
		return
	}
	err := h.svc.Restore(r.Context(), ws, number)
	if errors.Is(err, usecase.ErrNotFound) {
		problem.Write(w, http.StatusNotFound, "Версия не найдена", "")
		return
	}
	var s sites.Site
	if err == nil {
		s, err = h.sites.Site(r.Context(), ws)
	}
	if err != nil {
		log.L().Error(r.Context(), "restore version", "err", err)
		problem.Internal(w)
		return
	}
	problem.JSON(w, http.StatusOK, siteview.Summary(s, h.base))
}
