// Package get_site_version — GET /v1/site/versions/{number}: версия с манифестом.
package get_site_version

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/siteview"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/publishing"
	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/publishing"
)

// Version — версия по номеру (реализация — usecase/publishing.Service).
type Version interface {
	Version(ctx context.Context, workspaceID uuid.UUID, number int) (publishing.Version, error)
}

type Handler struct{ svc Version }

func New(svc Version) *Handler { return &Handler{svc: svc} }

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request, number int) {
	ws, ok := auth.WorkspaceID(r.Context())
	if !ok {
		problem.Unauthorized(w)
		return
	}
	v, err := h.svc.Version(r.Context(), ws, number)
	switch {
	case errors.Is(err, usecase.ErrNotFound):
		problem.Write(w, http.StatusNotFound, "Версия не найдена", "")
	case err != nil:
		log.L().Error(r.Context(), "get version", "err", err)
		problem.Internal(w)
	default:
		// Манифест отдаётся как сохранён: без разбора и повторной сборки.
		problem.JSON(w, http.StatusOK, struct {
			api.SiteVersion
			Manifest json.RawMessage `json:"manifest"`
		}{siteview.Version(v), v.Manifest})
	}
}
