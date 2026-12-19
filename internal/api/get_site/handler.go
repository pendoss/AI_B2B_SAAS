// Package get_site — GET /v1/site: витрина продавца и черновики страниц для конструктора.
package get_site

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/siteview"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/sites"
)

// Sites — чтение витрины (реализация — usecase/sites.Service).
type Sites interface {
	Site(ctx context.Context, workspaceID uuid.UUID) (sites.Site, error)
}

type Handler struct {
	svc            Sites
	storefrontBase string
}

func New(svc Sites, storefrontBase string) *Handler {
	return &Handler{svc: svc, storefrontBase: storefrontBase}
}

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
	ws, ok := auth.WorkspaceID(r.Context())
	if !ok {
		problem.Unauthorized(w)
		return
	}
	s, err := h.svc.Site(r.Context(), ws)
	if err != nil {
		log.L().Error(r.Context(), "get site", "err", err)
		problem.Internal(w)
		return
	}
	out, err := siteview.Site(s, h.storefrontBase)
	if err != nil {
		log.L().Error(r.Context(), "site view", "err", err)
		problem.Internal(w)
		return
	}
	problem.JSON(w, http.StatusOK, out)
}
