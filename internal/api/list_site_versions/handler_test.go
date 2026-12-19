package list_site_versions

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
)

type fake struct {
	list []publishing.Version
	err  error
}

func (f fake) Versions(context.Context, uuid.UUID) ([]publishing.Version, error) {
	return f.list, f.err
}

func TestListSiteVersions(t *testing.T) {
	call := func(f fake, signedIn bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/v1/site/versions", nil)
		if signedIn {
			r = r.WithContext(auth.WithWorkspace(r.Context(), uuid.Must(uuid.NewV7())))
		}
		w := httptest.NewRecorder()
		New(f).Handle(w, r)
		return w
	}
	if w := call(fake{}, false); w.Code != 401 {
		t.Fatalf("anon = %d", w.Code)
	}
	if w := call(fake{err: errors.New("db")}, true); w.Code != 500 {
		t.Fatalf("db = %d", w.Code)
	}
	var out struct{ Items []map[string]any }
	if w := call(fake{}, true); w.Code != 200 || json.NewDecoder(w.Body).Decode(&out) != nil || out.Items == nil {
		t.Fatalf("empty must be [] not null: %d %+v", w.Code, out)
	}
	w := call(fake{list: []publishing.Version{{Number: 2, ProductsCount: 3, Current: true}, {Number: 1}}}, true)
	_ = json.NewDecoder(w.Body).Decode(&out)
	if len(out.Items) != 2 || out.Items[0]["number"] != 2.0 || out.Items[0]["current"] != true || out.Items[0]["productsCount"] != 3.0 {
		t.Fatalf("items = %v", out.Items)
	}
}
