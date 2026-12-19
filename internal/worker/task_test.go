package worker

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/jobs"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/tasks"
)

func TestOnDecodesTypedTask(t *testing.T) {
	conn := uuid.Must(uuid.NewV7())
	var got tasks.ImportCards
	r := On(func(_ context.Context, _ jobs.Job, task tasks.ImportCards) error { got = task; return nil })
	if r.Kind != "import_cards" {
		t.Fatalf("kind = %q", r.Kind)
	}
	// аргументы в том виде, в каком их ставит session.Login
	args, _ := json.Marshal(tasks.ImportCards{ConnectionID: conn})
	if err := r.Handler(context.Background(), jobs.Job{Args: args}); err != nil || got.ConnectionID != conn {
		t.Fatalf("err = %v, got = %+v", err, got)
	}
	if string(args) != `{"connectionId":"`+conn.String()+`"}` {
		t.Fatalf("args = %s", args)
	}
	if err := r.Handler(context.Background(), jobs.Job{Args: []byte(`[1]`)}); !errors.Is(err, ErrBadArgs) {
		t.Fatalf("bad args: %v", err)
	}
	if h := Handlers(r); len(h) != 1 || h["import_cards"] == nil {
		t.Fatalf("handlers = %v", h)
	}
}

func TestFailuresRouteByKind(t *testing.T) {
	var got []string
	onFailed := Failures(
		OnFail[tasks.ImportCards](func(_ context.Context, j jobs.Job, cause error) { got = append(got, "import:"+cause.Error()) }),
		OnFail[tasks.PublishSite](func(_ context.Context, j jobs.Job, cause error) { got = append(got, "publish:"+cause.Error()) }),
	)
	onFailed(context.Background(), jobs.Job{Kind: "publish_site"}, errors.New("a"))
	onFailed(context.Background(), jobs.Job{Kind: "import_cards"}, errors.New("b"))
	onFailed(context.Background(), jobs.Job{Kind: "mirror_media"}, errors.New("c")) // без маршрута — ничего
	if len(got) != 2 || got[0] != "publish:a" || got[1] != "import:b" {
		t.Fatalf("got = %v", got)
	}
}

func TestPublishSiteTask(t *testing.T) {
	site := uuid.Must(uuid.NewV7())
	task := tasks.PublishSite{SiteID: site}
	args, _ := json.Marshal(task)
	if task.Kind() != "publish_site" || task.UniqueKey() != "publish_site:"+site.String() || string(args) != `{"siteId":"`+site.String()+`"}` {
		t.Fatalf("task = %s %s %s", task.Kind(), task.UniqueKey(), args)
	}
}
