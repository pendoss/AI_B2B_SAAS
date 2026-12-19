// Package moderate_review — PATCH /v1/reviews/{id}: показать отзыв на витрине, скрыть или закрепить.
package moderate_review

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/reviewview"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/reviews"
)

// Moderator — модерация отзыва (реализация — repository/reviews.Repo).
type Moderator interface {
	Moderate(ctx context.Context, workspaceID, reviewID uuid.UUID, status string, pinned bool) (reviews.Review, bool, error)
}

type Handler struct{ repo Moderator }

func New(repo Moderator) *Handler { return &Handler{repo: repo} }

const maxBody = 4 << 10

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request, id uuid.UUID) {
	ws, ok := auth.WorkspaceID(r.Context())
	if !ok {
		problem.Unauthorized(w)
		return
	}
	var req api.ModerateReviewRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&req); err != nil || !req.Status.Valid() {
		problem.Write(w, http.StatusBadRequest, "Неверный формат запроса", "Нужно поле status: shown или hidden")
		return
	}
	pinned := req.Pinned != nil && *req.Pinned
	if pinned && req.Status != api.ModerateReviewRequestStatusShown {
		problem.Write(w, http.StatusBadRequest, "Неверный формат запроса", "Закрепить можно только показанный отзыв")
		return
	}
	rv, found, err := h.repo.Moderate(r.Context(), ws, id, string(req.Status), pinned)
	if err != nil {
		log.L().Error(r.Context(), "moderate review", "err", err)
		problem.Internal(w)
		return
	}
	if !found {
		problem.Write(w, http.StatusNotFound, "Отзыв не найден", "")
		return
	}
	problem.JSON(w, http.StatusOK, reviewview.Review(rv))
}
