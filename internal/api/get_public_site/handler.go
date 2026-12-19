// Package get_public_site — GET /public/v1/sites/{slug}: манифест опубликованной версии.
// Без сессии: отдаёт только то, что и так видно на витрине.
package get_public_site

import (
	"context"
	"net/http"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/docview"
)

// Sites — опубликованное (реализация — usecase/publishing.Service).
type Sites interface {
	Public(ctx context.Context, slug string) (etag string, body []byte, err error)
}

type Handler struct{ svc Sites }

func New(svc Sites) *Handler { return &Handler{svc: svc} }

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request, slug string) {
	etag, body, err := h.svc.Public(r.Context(), slug)
	docview.Write(w, r, etag, body, err)
}
