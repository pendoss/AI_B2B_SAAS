// Package update_product — PATCH /v1/products/{id}: показать на витрине или скрыть товар либо его отзывы.
package update_product

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/productview"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/products"
)

// Products — правки товара (реализация — usecase/products.Service).
type Products interface {
	SetVisible(ctx context.Context, workspaceID, productID uuid.UUID, visible bool) (catalog.Detail, error)
	SetReviewsVisible(ctx context.Context, workspaceID, productID uuid.UUID, visible bool) (catalog.Detail, error)
}

type Handler struct{ svc Products }

func New(svc Products) *Handler { return &Handler{svc: svc} }

const maxBody = 4 << 10

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request, id uuid.UUID) {
	ws, ok := auth.WorkspaceID(r.Context())
	if !ok {
		problem.Unauthorized(w)
		return
	}
	var req struct {
		Visible        *bool `json:"visible"`
		ReviewsVisible *bool `json:"reviewsVisible"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&req); err != nil || (req.Visible == nil) == (req.ReviewsVisible == nil) {
		problem.Write(w, http.StatusBadRequest, "Неверный формат запроса", "Нужно одно поле — visible или reviewsVisible: true или false")
		return
	}
	set, value := h.svc.SetVisible, req.Visible
	if value == nil {
		set, value = h.svc.SetReviewsVisible, req.ReviewsVisible
	}
	d, err := set(r.Context(), ws, id, *value)
	switch {
	case errors.Is(err, usecase.ErrNotFound):
		problem.Write(w, http.StatusNotFound, "Товар не найден", "")
		return
	case errors.Is(err, usecase.ErrArchived):
		problem.Write(w, http.StatusUnprocessableEntity, "Товар в архиве",
			"Карточки больше нет на WB, поэтому её нельзя показать на витрине.")
		return
	case err != nil:
		log.L().Error(r.Context(), "update product", "err", err)
		problem.Internal(w)
		return
	}
	problem.JSON(w, http.StatusOK, productview.Product(d))
}
