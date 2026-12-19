package get_product

// Хендлер зависит от интерфейса Getter, поэтому проверяется без базы.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
)

type fakeGetter struct {
	gotWS, gotID uuid.UUID
	d            catalog.Detail
	found        bool
	err          error
}

func (f *fakeGetter) Get(_ context.Context, ws, id uuid.UUID) (catalog.Detail, bool, error) {
	f.gotWS, f.gotID = ws, id
	return f.d, f.found, f.err
}

func TestGetProduct(t *testing.T) {
	ws, id := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	call := func(f *fakeGetter, signedIn bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/v1/products/"+id.String(), nil)
		if signedIn {
			r = r.WithContext(auth.WithWorkspace(r.Context(), ws))
		}
		w := httptest.NewRecorder()
		New(f).Handle(w, r, id)
		return w
	}

	if w := call(&fakeGetter{}, false); w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous = %d", w.Code)
	}
	if w := call(&fakeGetter{}, true); w.Code != http.StatusNotFound {
		t.Fatalf("not found = %d", w.Code)
	}
	if w := call(&fakeGetter{err: errors.New("db down")}, true); w.Code != http.StatusInternalServerError {
		t.Fatalf("db error = %d", w.Code)
	}

	photo := uuid.Must(uuid.NewV7())
	updated := time.Date(2026, 11, 13, 12, 0, 0, 0, time.UTC)
	f := &fakeGetter{found: true, d: catalog.Detail{
		ID: id, NmID: 12345, GroupID: 77, Title: "Куртка", Brand: "Север", Description: "Тёплая",
		Status: "active", Visible: true, UpdatedAt: updated,
		Characteristics: json.RawMessage(`[{"id":1,"name":"Цвет","value":["красный"," синий ",""]},
			{"id":2,"name":"Вес, г","value":[350.5]},{"id":3,"name":"Пустая","value":[]},
			{"id":4,"name":"Сезон","value":"зима"},{"id":5,"name":"","value":["x"]}]`),
		Photos: []catalog.DetailPhoto{{AssetID: photo, URL: "https://cdn/1.webp", Visible: false}},
	}}
	w := call(f, true)
	if w.Code != http.StatusOK || f.gotWS != ws || f.gotID != id {
		t.Fatalf("ok = %d, ws %v id %v", w.Code, f.gotWS, f.gotID)
	}
	var out api.Product
	if err := json.NewDecoder(w.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.WbUrl != "https://www.wildberries.ru/catalog/12345/detail.aspx" || out.GroupId == nil || *out.GroupId != 77 ||
		out.VendorCode != nil || *out.Brand != "Север" || !out.Visible || out.SourceUpdatedAt != nil || !out.UpdatedAt.Equal(updated) {
		t.Fatalf("out = %+v", out)
	}
	if len(out.Photos) != 1 || out.Photos[0].Id != photo || out.Photos[0].Visible {
		t.Fatalf("photos = %+v", out.Photos)
	}
	want := []api.ProductCharacteristic{
		{Name: "Цвет", Values: []string{"красный", "синий"}},
		{Name: "Вес, г", Values: []string{"350.5"}},
		{Name: "Сезон", Values: []string{"зима"}},
	}
	if !reflect.DeepEqual(out.Characteristics, want) {
		t.Fatalf("characteristics = %+v", out.Characteristics)
	}

	// Без характеристик и фото — пустые массивы, а не null: фронт не проверяет на null.
	w = call(&fakeGetter{found: true, d: catalog.Detail{ID: id, NmID: 1, Status: "archived"}}, true)
	var raw map[string]any
	_ = json.NewDecoder(w.Body).Decode(&raw)
	if raw["photos"] == nil || raw["characteristics"] == nil {
		t.Fatalf("empty arrays must not be null: %v", raw)
	}
}
