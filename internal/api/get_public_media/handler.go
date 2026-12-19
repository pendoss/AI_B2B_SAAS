// Package get_public_media — GET /public/v1/sites/{slug}/media/{file}: картинка опубликованной витрины.
package get_public_media

import (
	"context"
	"io"
	"net/http"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/mediaview"
)

// Media — картинки опубликованных витрин (реализация — usecase/media.Service).
type Media interface {
	OpenPublic(ctx context.Context, slug, file string) (io.ReadCloser, string, error)
}

type Handler struct{ svc Media }

func New(svc Media) *Handler { return &Handler{svc: svc} }

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request, slug, file string) {
	body, mime, err := h.svc.OpenPublic(r.Context(), slug, file)
	mediaview.Write(w, r, body, mime, err, "public, max-age=31536000, immutable")
}
