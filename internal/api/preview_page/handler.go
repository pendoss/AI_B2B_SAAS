// Package preview_page — POST /v1/site/pages/{id}/preview: документ страницы для превью
// в конструкторе, собранный тем же кодом, что и публикация.
package preview_page

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/blocks"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/publishing"
)

// Previewer — сборка превью (реализация — usecase/publishing.Service).
type Previewer interface {
	Preview(ctx context.Context, workspaceID, pageID uuid.UUID, list []blocks.Block, nmID int64) (blocks.Doc, error)
}

type Handler struct{ svc Previewer }

func New(svc Previewer) *Handler { return &Handler{svc: svc} }

const maxBody = 1 << 20 // как у сохранения страницы

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request, id uuid.UUID) {
	ws, ok := auth.WorkspaceID(r.Context())
	if !ok {
		problem.Unauthorized(w)
		return
	}
	var req struct {
		Blocks *[]blocks.Block `json:"blocks"`
		NmID   int64           `json:"nmId"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&req); err != nil || req.Blocks == nil {
		problem.Write(w, http.StatusBadRequest, "Неверный формат страницы", "")
		return
	}
	doc, err := h.svc.Preview(r.Context(), ws, id, *req.Blocks, req.NmID)
	switch {
	case errors.Is(err, usecase.ErrNotFound):
		problem.Write(w, http.StatusNotFound, "Страница не найдена", "")
	case errors.Is(err, usecase.ErrNoProducts):
		problem.Write(w, http.StatusConflict, "Нет товаров на витрине", "Отметьте «На витрине» хотя бы у одного товара")
	case err != nil:
		log.L().Error(r.Context(), "preview page", "err", err)
		problem.Internal(w)
	default:
		problem.JSON(w, http.StatusOK, doc)
	}
}
