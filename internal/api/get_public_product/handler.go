// Package get_public_product — GET /public/v1/sites/{slug}/products/{nmId}: страница товара из версии.
package get_public_product

import (
	"context"
	"net/http"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/docview"
)

// Products — опубликованное (реализация — usecase/publishing.Service).
type Products interface {
	PublicProduct(ctx context.Context, slug string, nmID int64) (etag string, body []byte, err error)
}

type Handler struct{ svc Products }

func New(svc Products) *Handler { return &Handler{svc: svc} }

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request, slug string, nmID int64) {
	etag, body, err := h.svc.PublicProduct(r.Context(), slug, nmID)
	docview.Write(w, r, etag, body, err)
}
