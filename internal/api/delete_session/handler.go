// Package delete_session — DELETE /v1/session: выход.
package delete_session

import (
	"context"
	"net/http"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
)

// Sessions — то, что хендлеру нужно от сценария входа (реализация — session.Service).
type Sessions interface {
	Logout(ctx context.Context, sessionToken string) error
}

type Handler struct{ svc Sessions }

func New(svc Sessions) *Handler { return &Handler{svc: svc} }

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(auth.CookieName); err == nil && c.Value != "" {
		if err := h.svc.Logout(r.Context(), c.Value); err != nil {
			log.L().Error(r.Context(), "logout", "err", err)
		}
	}
	auth.ClearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}
