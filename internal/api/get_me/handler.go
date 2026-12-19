// Package get_me — GET /v1/me: текущее пространство продавца.
package get_me

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/meview"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/session"
)

// Sessions — то, что хендлеру нужно от сценария входа (реализация — session.Service).
type Sessions interface {
	Me(ctx context.Context, workspaceID uuid.UUID) (session.Me, error)
}

type Handler struct {
	svc            Sessions
	storefrontBase string
}

func New(svc Sessions, storefrontBase string) *Handler {
	return &Handler{svc: svc, storefrontBase: storefrontBase}
}

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
	ws, ok := auth.WorkspaceID(r.Context())
	if !ok {
		problem.Unauthorized(w)
		return
	}
	me, err := h.svc.Me(r.Context(), ws)
	if err != nil {
		log.L().Error(r.Context(), "me", "err", err)
		problem.Internal(w)
		return
	}
	problem.JSON(w, http.StatusOK, meview.From(me, h.storefrontBase, auth.Expires(r.Context())))
}
