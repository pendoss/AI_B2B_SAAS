// Package update_page — PUT /v1/site/pages/{id}: сохранить черновик страницы из конструктора.
package update_page

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/siteview"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/blocks"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/sites"
	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/sites"
)

// Pages — сохранение страницы (реализация — usecase/sites.Service).
type Pages interface {
	SavePage(ctx context.Context, workspaceID, pageID uuid.UUID, list []blocks.Block) (sites.Page, error)
}

type Handler struct{ svc Pages }

func New(svc Pages) *Handler { return &Handler{svc: svc} }

const maxBody = 1 << 20 // 30 блоков с текстами укладываются с большим запасом

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request, id uuid.UUID) {
	ws, ok := auth.WorkspaceID(r.Context())
	if !ok {
		problem.Unauthorized(w)
		return
	}
	var req struct {
		Blocks *[]blocks.Block `json:"blocks"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&req); err != nil || req.Blocks == nil {
		problem.Write(w, http.StatusBadRequest, "Неверный формат страницы", "")
		return
	}
	p, err := h.svc.SavePage(r.Context(), ws, id, *req.Blocks)
	var invalid blocks.Errors
	switch {
	case errors.As(err, &invalid):
		out := make([]problem.FieldError, 0, len(invalid))
		for _, e := range invalid {
			out = append(out, problem.FieldError{BlockID: e.BlockID, Field: e.Field, Message: e.Message})
		}
		problem.Invalid(w, "Страница не сохранена: исправьте ошибки в блоках", out)
		return
	case errors.Is(err, usecase.ErrPageNotFound):
		problem.Write(w, http.StatusNotFound, "Страница не найдена", "")
		return
	case err != nil:
		log.L().Error(r.Context(), "save page", "err", err)
		problem.Internal(w)
		return
	}
	out, err := siteview.Page(p)
	if err != nil {
		log.L().Error(r.Context(), "page view", "err", err)
		problem.Internal(w)
		return
	}
	problem.JSON(w, http.StatusOK, out)
}
