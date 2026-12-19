// Package get_product — GET /v1/products/{id}: товар целиком для просмотра в кабинете.
package get_product

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/productview"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
)

// Getter — товар по id (реализация — repository/catalog.Repo).
type Getter interface {
	Get(ctx context.Context, workspaceID, id uuid.UUID) (catalog.Detail, bool, error)
}

type Handler struct{ repo Getter }

func New(repo Getter) *Handler { return &Handler{repo: repo} }

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request, id uuid.UUID) {
	ws, ok := auth.WorkspaceID(r.Context())
	if !ok {
		problem.Unauthorized(w)
		return
	}
	d, found, err := h.repo.Get(r.Context(), ws, id)
	if err != nil {
		log.L().Error(r.Context(), "get product", "err", err)
		problem.Internal(w)
		return
	}
	if !found {
		problem.Write(w, http.StatusNotFound, "Товар не найден", "")
		return
	}
	problem.JSON(w, http.StatusOK, productview.Product(d))
}
