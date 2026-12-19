package restore_site_version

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

type fake struct {
	err, siteErr error
	number       int
}

func (f *fake) Restore(_ context.Context, _ uuid.UUID, n int) error { f.number = n; return f.err }
func (f *fake) Site(context.Context, uuid.UUID) (sites.Site, error) {
	return sites.Site{Slug: "sever", Status: "published"}, f.siteErr
}

func TestRestoreSiteVersion(t *testing.T) {
	call := func(f *fake, signedIn bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/v1/site/versions/2/restore", nil)
		if signedIn {
			r = r.WithContext(auth.WithWorkspace(r.Context(), uuid.Must(uuid.NewV7())))
		}
		w := httptest.NewRecorder()
		New(f, f, "https://wbsite.larek.tech").Handle(w, r, 2)
		return w
	}
	for _, c := range []struct {
		f        *fake
		signedIn bool
		want     int
	}{
		{&fake{}, false, 401}, {&fake{err: usecase.ErrNotFound}, true, 404},
		{&fake{err: errors.New("db")}, true, 500}, {&fake{siteErr: errors.New("db")}, true, 500},
	} {
		if w := call(c.f, c.signedIn); w.Code != c.want {
			t.Fatalf("code = %d, want %d", w.Code, c.want)
		}
	}
	f := &fake{}
	w := call(f, true)
	var out map[string]any
	_ = json.NewDecoder(w.Body).Decode(&out)
	if w.Code != 200 || f.number != 2 || out["status"] != "published" || out["url"] != "https://wbsite.larek.tech/s/sever" {
		t.Fatalf("out = %d %v", w.Code, out)
	}
}
