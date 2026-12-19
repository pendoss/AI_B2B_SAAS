package update_product

// Хендлер зависит от интерфейса Products, поэтому проверяется без базы.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/products"
)

type fakeProducts struct {
	gotWS, gotID uuid.UUID
	gotVisible   *bool
	gotReviews   *bool
	d            catalog.Detail
	err          error
}

func (f *fakeProducts) SetVisible(_ context.Context, ws, id uuid.UUID, visible bool) (catalog.Detail, error) {
	f.gotWS, f.gotID, f.gotVisible = ws, id, &visible
	return f.d, f.err
}

func (f *fakeProducts) SetReviewsVisible(_ context.Context, ws, id uuid.UUID, visible bool) (catalog.Detail, error) {
	f.gotWS, f.gotID, f.gotReviews = ws, id, &visible
	return f.d, f.err
}

func TestUpdateProduct(t *testing.T) {
	ws, id := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	call := func(f *fakeProducts, signedIn bool, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPatch, "/v1/products/"+id.String(), strings.NewReader(body))
		if signedIn {
			r = r.WithContext(auth.WithWorkspace(r.Context(), ws))
		}
		w := httptest.NewRecorder()
		New(f).Handle(w, r, id)
		return w
	}

	cases := []struct {
		name     string
		f        *fakeProducts
		signedIn bool
		body     string
		want     int
	}{
		{"без сессии", &fakeProducts{}, false, `{"visible":true}`, http.StatusUnauthorized},
		{"не JSON", &fakeProducts{}, true, `{`, http.StatusBadRequest},
		{"нет полей", &fakeProducts{}, true, `{}`, http.StatusBadRequest},
		{"оба поля сразу", &fakeProducts{}, true, `{"visible":true,"reviewsVisible":true}`, http.StatusBadRequest},
		{"visible не bool", &fakeProducts{}, true, `{"visible":"да"}`, http.StatusBadRequest},
		{"чужой товар", &fakeProducts{err: usecase.ErrNotFound}, true, `{"visible":true}`, http.StatusNotFound},
		{"архивный", &fakeProducts{err: usecase.ErrArchived}, true, `{"visible":true}`, http.StatusUnprocessableEntity},
		{"сбой базы", &fakeProducts{err: errors.New("db down")}, true, `{"visible":true}`, http.StatusInternalServerError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := call(c.f, c.signedIn, c.body)
			if w.Code != c.want {
				t.Fatalf("code = %d, want %d: %s", w.Code, c.want, w.Body)
			}
			if w.Code >= 400 && !strings.HasPrefix(w.Header().Get("Content-Type"), "application/problem+json") {
				t.Fatalf("content-type = %q", w.Header().Get("Content-Type"))
			}
		})
	}

	f := &fakeProducts{d: catalog.Detail{ID: id, NmID: 42, Title: "Кружка", Status: "active", Visible: false}}
	w := call(f, true, `{"visible":false}`)
	if w.Code != http.StatusOK || f.gotWS != ws || f.gotID != id || f.gotVisible == nil || *f.gotVisible {
		t.Fatalf("ok = %d ws=%v id=%v visible=%v", w.Code, f.gotWS, f.gotID, f.gotVisible)
	}
	var out api.Product
	if err := json.NewDecoder(w.Body).Decode(&out); err != nil || out.Id != id || out.NmId != 42 || out.Visible {
		t.Fatalf("out = %+v, %v", out, err)
	}

	f = &fakeProducts{d: catalog.Detail{ID: id, Status: "active"}}
	w = call(f, true, `{"reviewsVisible":false}`)
	if w.Code != http.StatusOK || f.gotID != id || f.gotVisible != nil || f.gotReviews == nil || *f.gotReviews || !strings.Contains(w.Body.String(), `"reviewsVisible":false`) {
		t.Fatalf("reviews = %d %+v %s", w.Code, f, w.Body)
	}
}
