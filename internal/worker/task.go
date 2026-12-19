package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/jobs"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/tasks"
)

// ErrBadArgs — аргументы задачи не разбираются; повтор не поможет.
var ErrBadArgs = errors.New("worker: bad task args")

// Route — обработчик одного вида задач.
type Route struct {
	Kind    string
	Handler Handler
}

// On делает обработчик задач типа T: разбирает аргументы из JSON и вызывает run
// с типизированной задачей. Вид задачи берётся из самого типа (T.Kind).
func On[T tasks.Task](run func(ctx context.Context, j jobs.Job, t T) error) Route {
	var zero T
	return Route{Kind: zero.Kind(), Handler: func(ctx context.Context, j jobs.Job) error {
		var t T
		if err := json.Unmarshal(j.Args, &t); err != nil {
			return fmt.Errorf("%w: %v", ErrBadArgs, err)
		}
		return run(ctx, j, t)
	}}
}

// Handlers собирает таблицу обработчиков для Runner.
func Handlers(routes ...Route) map[string]Handler {
	m := make(map[string]Handler, len(routes))
	for _, r := range routes {
		m[r.Kind] = r.Handler
	}
	return m
}

// FailRoute — что сделать, когда задача вида Kind провалена окончательно.
type FailRoute struct {
	Kind string
	Fn   func(ctx context.Context, j jobs.Job, cause error)
}

// OnFail — маршрут окончательного провала для задач типа T (вид — из самого типа).
func OnFail[T tasks.Task](fn func(ctx context.Context, j jobs.Job, cause error)) FailRoute {
	var zero T
	return FailRoute{Kind: zero.Kind(), Fn: fn}
}

// Failures собирает Runner.OnFailed: вызывает маршрут по виду задачи, остальные пропускает.
func Failures(routes ...FailRoute) func(ctx context.Context, j jobs.Job, cause error) {
	m := make(map[string]func(context.Context, jobs.Job, error), len(routes))
	for _, r := range routes {
		m[r.Kind] = r.Fn
	}
	return func(ctx context.Context, j jobs.Job, cause error) {
		if fn := m[j.Kind]; fn != nil {
			fn(ctx, j, cause)
		}
	}
}
