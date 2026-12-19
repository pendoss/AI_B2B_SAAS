// Package get_media — GET /v1/media/{file}: своя картинка для превью в конструкторе.
package get_media

import (
	"context"
	"io"
	"net/http"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/mediaview"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
)

// Media — картинки пространства (реализация — usecase/media.Service).
type Media interface {
	Open(ctx context.Context, workspaceID uuid.UUID, file string) (io.ReadCloser, string, error)
}

type Handler struct{ svc Media }

func New(svc Media) *Handler { return &Handler{svc: svc} }

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request, file string) {
	ws, ok := auth.WorkspaceID(r.Context())
	if !ok {
		problem.Unauthorized(w)
		return
	}
	body, mime, err := h.svc.Open(r.Context(), ws, file)
	mediaview.Write(w, r, body, mime, err, "private, max-age=86400")
}
