// Package create_session — POST /v1/session: вход по токену WB;
// POST /v1/session/demo: вход в демо-магазин без токена.
package create_session

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/meview"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/session"
)

// Sessions — то, что хендлеру нужно от сценария входа (реализация — session.Service).
type Sessions interface {
	Login(ctx context.Context, raw, userAgent string) (session.LoginResult, error)
	DemoLogin(ctx context.Context, userAgent string) (session.LoginResult, error)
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
	var req api.CreateSessionRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil || len(strings.TrimSpace(req.Token)) < 20 {
		problem.Write(w, http.StatusBadRequest, "Это не похоже на токен WB", "")
		return
	}
	res, err := h.svc.Login(r.Context(), req.Token, r.UserAgent())
	if err != nil {
		writeLoginError(w, r, err)
		return
	}
	h.signedIn(w, r, res)
}

// HandleDemo — вход в демо: та же cookie и тот же ответ, что у обычного входа.
func (h *Handler) HandleDemo(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.DemoLogin(r.Context(), r.UserAgent())
	if err != nil {
		log.L().Error(r.Context(), "demo login", "err", err)
		problem.Write(w, http.StatusServiceUnavailable, "Демо сейчас недоступно", "Попробуйте через минуту.")
		return
	}
	h.signedIn(w, r, res)
}

// signedIn ставит cookie сессии и отвечает пространством, как GET /v1/me.
func (h *Handler) signedIn(w http.ResponseWriter, r *http.Request, res session.LoginResult) {
	auth.SetCookie(w, res.SessionToken, res.ExpiresAt)
	me, err := h.svc.Me(r.Context(), res.WorkspaceID)
	if err != nil {
		log.L().Error(r.Context(), "login: me", "err", err)
		problem.Internal(w)
		return
	}
	problem.JSON(w, http.StatusOK, meview.From(me, h.storefrontBase, res.ExpiresAt))
}
