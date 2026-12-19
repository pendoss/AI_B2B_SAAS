package list_product_reviews

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/reviews"
)

type fakeLister struct {
	ws, product   uuid.UUID
	offset, limit int
	page          reviews.Page
	found         bool
	err           error
}

func (f *fakeLister) List(_ context.Context, ws, product uuid.UUID, offset, limit int) (reviews.Page, bool, error) {
	f.ws, f.product, f.offset, f.limit = ws, product, offset, limit
	return f.page, f.found, f.err
}

func TestListProductReviews(t *testing.T) {
	ws, id := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	ptr := func(n int) *int { return &n }
	call := func(f *fakeLister, signedIn bool, p api.ListProductReviewsParams) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/v1/products/"+id.String()+"/reviews", nil)
		if signedIn {
			r = r.WithContext(auth.WithWorkspace(r.Context(), ws))
		}
		w := httptest.NewRecorder()
		New(f).Handle(w, r, id, p)
		return w
	}

	if w := call(&fakeLister{}, false, api.ListProductReviewsParams{}); w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous = %d", w.Code)
	}
	if w := call(&fakeLister{}, true, api.ListProductReviewsParams{}); w.Code != http.StatusNotFound {
		t.Fatalf("not found = %d", w.Code)
	}
	if w := call(&fakeLister{err: errors.New("db down")}, true, api.ListProductReviewsParams{}); w.Code != http.StatusInternalServerError {
		t.Fatalf("db error = %d", w.Code)
	}

	// Лимит вне 1..100 — по умолчанию 20; отрицательный offset — 0.
	f := &fakeLister{found: true}
	call(f, true, api.ListProductReviewsParams{Offset: ptr(-1), Limit: ptr(500)})
	if f.ws != ws || f.product != id || f.offset != 0 || f.limit != 20 {
		t.Fatalf("query = %+v", f)
	}

	rid := uuid.Must(uuid.NewV7())
	f = &fakeLister{found: true, page: reviews.Page{Total: 7, Shown: 2, Items: []reviews.Review{{
		ID: rid, Rating: 5, Text: "Тёплая", Author: "Анна", CreatedAt: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		Status: "shown", Pinned: true,
	}}}}
	w := call(f, true, api.ListProductReviewsParams{Offset: ptr(20), Limit: ptr(10)})
	if w.Code != http.StatusOK || f.offset != 20 || f.limit != 10 {
		t.Fatalf("ok = %d, query %+v", w.Code, f)
	}
	var got map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &got)
	item := got["items"].([]any)[0].(map[string]any)
	if got["total"] != 7.0 || got["shown"] != 2.0 || item["id"] != rid.String() || item["text"] != "Тёплая" ||
		item["author"] != "Анна" || item["status"] != "shown" || item["pinned"] != true {
		t.Fatalf("body = %s", w.Body)
	}
	if _, ok := item["pros"]; ok {
		t.Fatalf("пустые поля не отдаются: %s", w.Body)
	}
}
