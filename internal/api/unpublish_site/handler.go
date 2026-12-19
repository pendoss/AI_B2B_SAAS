// Package unpublish_site — POST /v1/site/unpublish: снять витрину, версии сохраняются.
package unpublish_site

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

// Unpublisher — снятие с публикации (реализация — usecase/publishing.Service).
type Unpublisher interface {
	Unpublish(ctx context.Context, workspaceID uuid.UUID) error
}

// Sites — витрина после снятия (реализация — usecase/sites.Service).
type Sites interface {
	Site(ctx context.Context, workspaceID uuid.UUID) (sites.Site, error)
}

type Handler struct {
	svc   Unpublisher
	sites Sites
	base  string
}

func New(svc Unpublisher, s Sites, storefrontBase string) *Handler {
	return &Handler{svc: svc, sites: s, base: storefrontBase}
}

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
	ws, ok := auth.WorkspaceID(r.Context())
	if !ok {
		problem.Unauthorized(w)
		return
	}
	err := h.svc.Unpublish(r.Context(), ws)
	if errors.Is(err, usecase.ErrNotPublished) {
		problem.Write(w, http.StatusUnprocessableEntity, "Витрина не опубликована", "")
		return
	}
	var s sites.Site
	if err == nil {
		s, err = h.sites.Site(r.Context(), ws)
	}
	if err != nil {
		log.L().Error(r.Context(), "unpublish", "err", err)
		problem.Internal(w)
		return
	}
	problem.JSON(w, http.StatusOK, siteview.Summary(s, h.base))
}
