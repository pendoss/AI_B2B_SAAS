package bulk_update_products

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
)

type fakeProducts struct {
	called     bool
	gotIDs     []uuid.UUID
	gotVisible bool
	n          int
	err        error
}

func (f *fakeProducts) SetVisibleMany(_ context.Context, _ uuid.UUID, ids []uuid.UUID, visible bool) (int, error) {
	f.called, f.gotIDs, f.gotVisible = true, ids, visible
	return f.n, f.err
}

func TestBulkUpdateProducts(t *testing.T) {
	ws := uuid.Must(uuid.NewV7())
	call := func(f *fakeProducts, signedIn bool, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/v1/products/bulk", strings.NewReader(body))
		if signedIn {
			r = r.WithContext(auth.WithWorkspace(r.Context(), ws))
		}
		w := httptest.NewRecorder()
		New(f).Handle(w, r)
		return w
	}
	id := uuid.Must(uuid.NewV7())
	many := make([]string, MaxIDs+1)
	for i := range many {
		many[i] = fmt.Sprintf("%q", uuid.Must(uuid.NewV7()).String())
	}

	bad := []struct{ name, body string }{
		{"не JSON", `[`},
		{"нет visible", `{"all":true}`},
		{"ни ids, ни all", `{"visible":true}`},
		{"и ids, и all", `{"ids":["` + id.String() + `"],"all":true,"visible":true}`},
		{"неверный uuid", `{"ids":["x"],"visible":true}`},
		{"больше предела", `{"ids":[` + strings.Join(many, ",") + `],"visible":true}`},
	}
	for _, c := range bad {
		t.Run(c.name, func(t *testing.T) {
			f := &fakeProducts{}
			if w := call(f, true, c.body); w.Code != http.StatusBadRequest || f.called {
				t.Fatalf("code = %d, called = %v", w.Code, f.called)
			}
		})
	}

	if w := call(&fakeProducts{}, false, `{"all":true,"visible":true}`); w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous = %d", w.Code)
	}
	if w := call(&fakeProducts{err: errors.New("db down")}, true, `{"all":true,"visible":true}`); w.Code != http.StatusInternalServerError {
		t.Fatalf("db error = %d", w.Code)
	}

	// all=true — ids nil (все товары).
	f := &fakeProducts{n: 36}
	w := call(f, true, `{"all":true,"visible":true}`)
	var out struct{ Changed int }
	_ = json.NewDecoder(w.Body).Decode(&out)
	if w.Code != http.StatusOK || out.Changed != 36 || f.gotIDs != nil || !f.gotVisible {
		t.Fatalf("all: %d %+v ids=%v", w.Code, out, f.gotIDs)
	}

	// Список id; пустой список — не nil, то есть «никакие», а не «все».
	f = &fakeProducts{n: 1}
	if w := call(f, true, `{"ids":["`+id.String()+`"],"visible":false}`); w.Code != http.StatusOK || len(f.gotIDs) != 1 || f.gotIDs[0] != id || f.gotVisible {
		t.Fatalf("ids: %d %v", w.Code, f.gotIDs)
	}
	f = &fakeProducts{}
	if w := call(f, true, `{"ids":[],"visible":false}`); w.Code != http.StatusOK || f.gotIDs == nil || len(f.gotIDs) != 0 {
		t.Fatalf("empty ids: %d %v", w.Code, f.gotIDs)
	}
}
