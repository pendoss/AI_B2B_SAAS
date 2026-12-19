// Package syncing — обновление карточек и отзывов с WB по кнопке продавца.
package syncing

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/accounts"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/tasks"
)

// Accounts — подключение пространства (реализация — repository/accounts.Repo).
type Accounts interface {
	Overview(ctx context.Context, workspaceID uuid.UUID) (accounts.Overview, error)
}

// Jobs — постановка задачи (реализация — repository/jobs.Repo).
type Jobs interface {
	EnqueueID(ctx context.Context, kind string, workspaceID uuid.UUID, args any, uniqueKey string) (uuid.UUID, bool, error)
}

// ErrBusy — прежний импорт заканчивается прямо сейчас, нужно повторить.
var ErrBusy = errors.New("syncing: try again")

type Service struct {
	Accounts Accounts
	Jobs     Jobs
}

// Start ставит импорт карточек или отзывов и возвращает id задачи — он же id прогона.
// Такой импорт уже ждёт или идёт — второй не ставится, вернётся id первого.
func (s *Service) Start(ctx context.Context, workspaceID uuid.UUID, reviews bool) (uuid.UUID, error) {
	o, err := s.Accounts.Overview(ctx, workspaceID)
	if err != nil {
		return uuid.Nil, err
	}
	var task interface {
		tasks.Task
		UniqueKey() string
	} = tasks.ImportCards{ConnectionID: o.ConnectionID, SkipReviews: true}
	if reviews {
		task = tasks.ImportReviews{ConnectionID: o.ConnectionID}
	}
	id, _, err := s.Jobs.EnqueueID(ctx, task.Kind(), workspaceID, task, task.UniqueKey())
	if err == nil && id == uuid.Nil {
		err = ErrBusy
	}
	return id, err
}
