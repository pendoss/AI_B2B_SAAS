package get_site_version

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/publishing"
	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/publishing"
)

type fake struct {
	v   publishing.Version
	err error
}

func (f fake) Version(context.Context, uuid.UUID, int) (publishing.Version, error) { return f.v, f.err }

func TestGetSiteVersion(t *testing.T) {
	call := func(f fake, signedIn bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/v1/site/versions/1", nil)
		if signedIn {
			r = r.WithContext(auth.WithWorkspace(r.Context(), uuid.Must(uuid.NewV7())))
		}
		w := httptest.NewRecorder()
		New(f).Handle(w, r, 1)
		return w
	}
	for _, c := range []struct {
		f        fake
		signedIn bool
		want     int
	}{{fake{}, false, 401}, {fake{err: usecase.ErrNotFound}, true, 404}, {fake{err: errors.New("db")}, true, 500}} {
		if w := call(c.f, c.signedIn); w.Code != c.want {
			t.Fatalf("code = %d, want %d", w.Code, c.want)
		}
	}
	w := call(fake{v: publishing.Version{Number: 1, Current: true, Manifest: json.RawMessage(`{"schema":"wbsite.site/1"}`)}}, true)
	var out map[string]any
	_ = json.NewDecoder(w.Body).Decode(&out)
	if w.Code != 200 || out["number"] != 1.0 || out["manifest"].(map[string]any)["schema"] != "wbsite.site/1" {
		t.Fatalf("out = %d %v", w.Code, out)
	}
}
