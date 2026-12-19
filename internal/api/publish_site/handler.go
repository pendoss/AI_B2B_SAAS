// Package publish_site — POST /v1/site/publish: проверить правила и поставить задачу публикации.
package publish_site

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/publishing"
)

// Publisher — постановка публикации (реализация — usecase/publishing.Service).
type Publisher interface {
	Request(ctx context.Context, workspaceID uuid.UUID) (uuid.UUID, error)
}

type Handler struct{ svc Publisher }

func New(svc Publisher) *Handler { return &Handler{svc: svc} }

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
	ws, ok := auth.WorkspaceID(r.Context())
	if !ok {
		problem.Unauthorized(w)
		return
	}
	id, err := h.svc.Request(r.Context(), ws)
	var invalid usecase.Invalid
	switch {
	case errors.As(err, &invalid):
		out := make([]problem.FieldError, 0, len(invalid))
		for _, e := range invalid {
			out = append(out, problem.FieldError{Page: e.Page, BlockID: e.BlockID, Field: e.Field, Message: e.Message})
		}
		problem.Invalid(w, "Витрину нельзя опубликовать: исправьте ошибки", out)
	case errors.Is(err, usecase.ErrBusy):
		problem.Write(w, http.StatusServiceUnavailable, "Предыдущая публикация завершается", "Нажмите «Опубликовать» ещё раз через пару секунд.")
	case err != nil:
		log.L().Error(r.Context(), "request publish", "err", err)
		problem.Internal(w)
	default:
		problem.JSON(w, http.StatusAccepted, api.JobRef{JobId: id})
	}
}
