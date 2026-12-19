package unpublish_site

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/sites"
	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/publishing"
)

type fake struct{ err, siteErr error }

func (f fake) Unpublish(context.Context, uuid.UUID) error { return f.err }
func (f fake) Site(context.Context, uuid.UUID) (sites.Site, error) {
	return sites.Site{Slug: "sever", Status: "unpublished"}, f.siteErr
}

func TestUnpublishSite(t *testing.T) {
	call := func(f fake, signedIn bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/v1/site/unpublish", nil)
		if signedIn {
			r = r.WithContext(auth.WithWorkspace(r.Context(), uuid.Must(uuid.NewV7())))
		}
		w := httptest.NewRecorder()
		New(f, f, "https://wbsite.larek.tech").Handle(w, r)
		return w
	}
	for _, c := range []struct {
		f        fake
		signedIn bool
		want     int
	}{
		{fake{}, false, 401}, {fake{err: usecase.ErrNotPublished}, true, 422},
		{fake{err: errors.New("db")}, true, 500}, {fake{siteErr: errors.New("db")}, true, 500},
	} {
		if w := call(c.f, c.signedIn); w.Code != c.want {
			t.Fatalf("code = %d, want %d", w.Code, c.want)
		}
	}
	var out map[string]any
	w := call(fake{}, true)
	_ = json.NewDecoder(w.Body).Decode(&out)
	if w.Code != 200 || out["status"] != "unpublished" || out["url"] != nil {
		t.Fatalf("out = %d %v", w.Code, out) // снятая витрина — без ссылки
	}
}
