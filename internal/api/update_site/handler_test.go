package update_site

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/sites"
	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/sites"
)

type fake struct {
	accent string
	err    error
}

func (f *fake) SetAccent(_ context.Context, _ uuid.UUID, accent string) (sites.Site, error) {
	f.accent = accent
	return sites.Site{Slug: "sever", Status: "draft", Theme: json.RawMessage(`{"accent":"` + accent + `"}`)}, f.err
}

func TestUpdateSite(t *testing.T) {
	call := func(f *fake, signedIn bool, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPatch, "/v1/site", strings.NewReader(body))
		if signedIn {
			r = r.WithContext(auth.WithWorkspace(r.Context(), uuid.Must(uuid.NewV7())))
		}
		w := httptest.NewRecorder()
		New(f, "https://wbsite.larek.tech").Handle(w, r)
		return w
	}
	for _, c := range []struct {
		name     string
		f        *fake
		signedIn bool
		body     string
		want     int
	}{
		{"без сессии", &fake{}, false, `{"theme":{"accent":"#1d4ed8"}}`, 401},
		{"не JSON", &fake{}, true, `{`, 400},
		{"нет theme", &fake{}, true, `{}`, 400},
		{"не тот цвет", &fake{err: usecase.ErrBadAccent}, true, `{"theme":{"accent":"red"}}`, 400},
		{"сбой", &fake{err: errors.New("db")}, true, `{"theme":{"accent":"#1d4ed8"}}`, 500},
	} {
		t.Run(c.name, func(t *testing.T) {
			if w := call(c.f, c.signedIn, c.body); w.Code != c.want {
				t.Fatalf("code = %d, want %d", w.Code, c.want)
			}
		})
	}
	f := &fake{}
	w := call(f, true, `{"theme":{"accent":"#1d4ed8"}}`)
	var out map[string]any
	_ = json.NewDecoder(w.Body).Decode(&out)
	if w.Code != 200 || f.accent != "#1d4ed8" || out["theme"].(map[string]any)["accent"] != "#1d4ed8" {
		t.Fatalf("ok = %d %v", w.Code, out)
	}
}
