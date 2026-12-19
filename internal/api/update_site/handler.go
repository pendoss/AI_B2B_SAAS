// Package update_site — PATCH /v1/site: оформление витрины (цвет магазина).
package update_site

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/siteview"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/sites"
	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/sites"
)

// Sites — оформление витрины (реализация — usecase/sites.Service).
type Sites interface {
	SetAccent(ctx context.Context, workspaceID uuid.UUID, accent string) (sites.Site, error)
}

type Handler struct {
	svc  Sites
	base string
}

func New(svc Sites, storefrontBase string) *Handler { return &Handler{svc: svc, base: storefrontBase} }

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
	ws, ok := auth.WorkspaceID(r.Context())
	if !ok {
		problem.Unauthorized(w)
		return
	}
	var req struct {
		Theme *struct {
			Accent string `json:"accent"`
		} `json:"theme"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&req); err != nil || req.Theme == nil {
		problem.Write(w, http.StatusBadRequest, "Неверный формат запроса", "Нужно поле theme.accent")
		return
	}
	s, err := h.svc.SetAccent(r.Context(), ws, req.Theme.Accent)
	if errors.Is(err, usecase.ErrBadAccent) {
		problem.Write(w, http.StatusBadRequest, "Неверный цвет", "Цвет — в формате #rrggbb")
		return
	}
	var out any
	if err == nil {
		out, err = siteview.Site(s, h.base)
	}
	if err != nil {
		log.L().Error(r.Context(), "set accent", "err", err)
		problem.Internal(w)
		return
	}
	problem.JSON(w, http.StatusOK, out)
}
