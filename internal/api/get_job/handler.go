// Package get_job — GET /v1/jobs/{id}: статус фоновой задачи своего пространства.
package get_job

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/jobs"
)

// Jobs — задача по id в пространстве (реализация — repository/jobs.Repo).
type Jobs interface {
	Status(ctx context.Context, workspaceID, id uuid.UUID) (jobs.Status, bool, error)
}

type Handler struct{ jobs Jobs }

func New(j Jobs) *Handler { return &Handler{jobs: j} }

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request, id uuid.UUID) {
	ws, ok := auth.WorkspaceID(r.Context())
	if !ok {
		problem.Unauthorized(w)
		return
	}
	s, found, err := h.jobs.Status(r.Context(), ws, id)
	if err != nil {
		log.L().Error(r.Context(), "job status", "err", err)
		problem.Internal(w)
		return
	}
	if !found {
		problem.Write(w, http.StatusNotFound, "Задача не найдена", "")
		return
	}
	out := api.Job{Id: s.ID, Kind: s.Kind, Status: api.JobStatus(s.State), CreatedAt: s.CreatedAt, FinishedAt: s.FinishedAt}
	if s.Error != "" {
		out.Error = &s.Error
	}
	problem.JSON(w, http.StatusOK, out)
}
