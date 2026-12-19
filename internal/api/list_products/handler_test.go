package list_products

// Хендлер зависит от интерфейса Lister, поэтому проверяется без базы.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
)

type fakeLister struct {
	got   catalog.ListQuery
	items []catalog.ListItem
}

func (f *fakeLister) List(_ context.Context, q catalog.ListQuery) ([]catalog.ListItem, int, error) {
	f.got = q
	return f.items, 7, nil
}

func ptr[T any](v T) *T { return &v }

func TestListProducts(t *testing.T) {
	ws := uuid.Must(uuid.NewV7())
	call := func(f *fakeLister, p api.ListProductsParams, signedIn bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/v1/products", nil)
		if signedIn {
			r = r.WithContext(auth.WithWorkspace(r.Context(), ws))
		}
		w := httptest.NewRecorder()
		New(f).Handle(w, r, p)
		return w
	}

	if w := call(&fakeLister{}, api.ListProductsParams{}, false); w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous = %d", w.Code)
	}
	if w := call(&fakeLister{}, api.ListProductsParams{Cursor: ptr("abc")}, true); w.Code != http.StatusBadRequest {
		t.Fatalf("bad cursor = %d", w.Code)
	}

	f := &fakeLister{}
	call(f, api.ListProductsParams{Limit: ptr(500), Q: ptr("  куртка ")}, true)
	if f.got.WorkspaceID != ws || f.got.Limit != 50 || f.got.Search != "куртка" || f.got.After != nil {
		t.Fatalf("query = %+v", f.got)
	}

	f = &fakeLister{items: []catalog.ListItem{{NmID: 30, Title: "A", Brand: "B"}, {NmID: 20, Title: "C"}}}
	w := call(f, api.ListProductsParams{Limit: ptr(2), Cursor: ptr("40")}, true)
	var out api.ProductList
	_ = json.NewDecoder(w.Body).Decode(&out)
	if f.got.After == nil || f.got.After.NmID != 40 || out.Total != 7 || len(out.Items) != 2 ||
		out.NextCursor == nil || *out.NextCursor != "20" || out.Items[1].Brand != nil || *out.Items[0].Brand != "B" {
		t.Fatalf("out = %+v, query = %+v", out, f.got)
	}
}
