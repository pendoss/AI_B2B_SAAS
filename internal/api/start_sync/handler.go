// Package start_sync — POST /v1/sync/runs: обновить карточки или отзывы с WB.
package start_sync

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/syncing"
)

// Starter — постановка импорта (реализация — usecase/syncing.Service).
type Starter interface {
	Start(ctx context.Context, workspaceID uuid.UUID, reviews bool) (uuid.UUID, error)
}

type Handler struct{ svc Starter }

func New(svc Starter) *Handler { return &Handler{svc: svc} }

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
	ws, ok := auth.WorkspaceID(r.Context())
	if !ok {
		problem.Unauthorized(w)
		return
	}
	var req struct {
		Kind string `json:"kind"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req); err != nil || (req.Kind != "cards" && req.Kind != "reviews") {
		problem.Write(w, http.StatusBadRequest, "Неверный формат запроса", "Нужно поле kind: cards или reviews")
		return
	}
	id, err := h.svc.Start(r.Context(), ws, req.Kind == "reviews")
	switch {
	case errors.Is(err, syncing.ErrBusy):
		problem.Write(w, http.StatusServiceUnavailable, "Предыдущее обновление завершается", "Нажмите ещё раз через пару секунд.")
	case err != nil:
		log.L().Error(r.Context(), "start sync", "err", err)
		problem.Internal(w)
	default:
		problem.JSON(w, http.StatusAccepted, api.JobRef{JobId: id})
	}
}
