// Package list_product_reviews — GET /v1/products/{id}/reviews: отзывы товара для модерации.
package list_product_reviews

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/reviewview"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/reviews"
)

// Lister — отзывы товара (реализация — repository/reviews.Repo).
type Lister interface {
	List(ctx context.Context, workspaceID, productID uuid.UUID, offset, limit int) (reviews.Page, bool, error)
}

type Handler struct{ repo Lister }

func New(repo Lister) *Handler { return &Handler{repo: repo} }

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request, id uuid.UUID, p api.ListProductReviewsParams) {
	ws, ok := auth.WorkspaceID(r.Context())
	if !ok {
		problem.Unauthorized(w)
		return
	}
	offset, limit := 0, 20
	if p.Offset != nil && *p.Offset > 0 {
		offset = *p.Offset
	}
	if p.Limit != nil && *p.Limit >= 1 && *p.Limit <= 100 {
		limit = *p.Limit
	}
	page, found, err := h.repo.List(r.Context(), ws, id, offset, limit)
	if err != nil {
		log.L().Error(r.Context(), "list product reviews", "err", err)
		problem.Internal(w)
		return
	}
	if !found {
		problem.Write(w, http.StatusNotFound, "Товар не найден", "")
		return
	}
	out := api.ReviewList{Items: make([]api.Review, 0, len(page.Items)), Total: page.Total, Shown: page.Shown}
	for _, rv := range page.Items {
		out.Items = append(out.Items, reviewview.Review(rv))
	}
	problem.JSON(w, http.StatusOK, out)
}
