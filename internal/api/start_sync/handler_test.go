package start_sync

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/syncing"
)

type stub struct {
	id      uuid.UUID
	err     error
	reviews bool
	calls   int
}

func (s *stub) Start(_ context.Context, _ uuid.UUID, reviews bool) (uuid.UUID, error) {
	s.calls, s.reviews = s.calls+1, reviews
	return s.id, s.err
}

func TestStartSync(t *testing.T) {
	id := uuid.New()
	for _, c := range []struct {
		name, body string
		anonymous  bool
		err        error
		want       int
	}{
		{name: "без сессии", body: `{"kind":"cards"}`, anonymous: true, want: 401},
		{name: "не JSON", body: `{`, want: 400},
		{name: "неизвестный вид", body: `{"kind":"photos"}`, want: 400},
		{name: "прежний заканчивается", body: `{"kind":"cards"}`, err: syncing.ErrBusy, want: 503},
		{name: "сбой", body: `{"kind":"cards"}`, err: errors.New("db down"), want: 500},
		{name: "карточки", body: `{"kind":"cards"}`, want: 202},
		{name: "отзывы", body: `{"kind":"reviews"}`, want: 202},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := &stub{id: id, err: c.err}
			r := httptest.NewRequest(http.MethodPost, "/v1/sync/runs", strings.NewReader(c.body))
			if !c.anonymous {
				r = r.WithContext(auth.WithWorkspace(r.Context(), uuid.New()))
			}
			w := httptest.NewRecorder()
			New(s).Handle(w, r)
			if w.Code != c.want || strings.Contains(w.Body.String(), "db down") {
				t.Fatalf("%d %s", w.Code, w.Body)
			}
			if c.want == 202 && (!strings.Contains(w.Body.String(), id.String()) || s.reviews != strings.Contains(c.body, "reviews")) {
				t.Fatalf("%s %+v", w.Body, s)
			}
			if (c.want == 400 || c.want == 401) && s.calls != 0 {
				t.Fatal("импорт поставлен по неверному запросу")
			}
		})
	}
}
