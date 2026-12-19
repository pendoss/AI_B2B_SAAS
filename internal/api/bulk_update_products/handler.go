// Package bulk_update_products — POST /v1/products/bulk: показать или скрыть сразу много товаров.
package bulk_update_products

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
)

// Products — правки товаров (реализация — usecase/products.Service).
type Products interface {
	SetVisibleMany(ctx context.Context, workspaceID uuid.UUID, ids []uuid.UUID, visible bool) (int, error)
}

type Handler struct{ svc Products }

func New(svc Products) *Handler { return &Handler{svc: svc} }

// MaxIDs — как maxItems в api/schema.yaml.
const MaxIDs = 200

const maxBody = 64 << 10

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
	ws, ok := auth.WorkspaceID(r.Context())
	if !ok {
		problem.Unauthorized(w)
		return
	}
	var req struct {
		IDs     *[]uuid.UUID `json:"ids"`
		All     bool         `json:"all"`
		Visible *bool        `json:"visible"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&req); err != nil || req.Visible == nil {
		problem.Write(w, http.StatusBadRequest, "Неверный формат запроса", "Нужно поле visible: true или false")
		return
	}
	if req.All == (req.IDs != nil) {
		problem.Write(w, http.StatusBadRequest, "Неверный формат запроса", "Нужно одно из двух: ids или all=true")
		return
	}
	var ids []uuid.UUID // nil — все товары
	if req.IDs != nil {
		if len(*req.IDs) > MaxIDs {
			problem.Write(w, http.StatusBadRequest, "Слишком много товаров", "Не больше 200 за раз; для всех — all=true")
			return
		}
		ids = append([]uuid.UUID{}, *req.IDs...)
	}
	n, err := h.svc.SetVisibleMany(r.Context(), ws, ids, *req.Visible)
	if err != nil {
		log.L().Error(r.Context(), "set products visible", "err", err)
		problem.Internal(w)
		return
	}
	problem.JSON(w, http.StatusOK, api.BulkUpdateProductsResult{Changed: n})
}
