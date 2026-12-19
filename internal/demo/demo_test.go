package demo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/blocks"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/slug"
)

// В демо можно читать, смотреть превью и выйти; любая запись — 403 с объяснением.
// Чужое пространство и запрос без сессии middleware не трогает.
func TestReadOnly(t *testing.T) {
	h := ReadOnly(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) }))
	call := func(ws uuid.UUID, method, path string) int {
		r := httptest.NewRequest(method, path, nil)
		if ws != uuid.Nil {
			r = r.WithContext(auth.WithWorkspace(r.Context(), ws))
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code == http.StatusForbidden && !strings.Contains(w.Body.String(), "Это демо-магазин") {
			t.Fatalf("403 без объяснения: %s", w.Body)
		}
		return w.Code
	}
	page := "/v1/site/pages/" + uuid.NewString()
	cases := []struct {
		ws           uuid.UUID
		method, path string
		want         int
	}{
		{WorkspaceID, "GET", "/v1/products", http.StatusTeapot},
		{WorkspaceID, "POST", page + "/preview", http.StatusTeapot},
		{WorkspaceID, "DELETE", "/v1/session", http.StatusTeapot},
		{WorkspaceID, "PUT", page, http.StatusForbidden},
		{WorkspaceID, "POST", "/v1/site/publish", http.StatusForbidden},
		{WorkspaceID, "PATCH", "/v1/reviews/" + uuid.NewString(), http.StatusForbidden},
		{WorkspaceID, "PATCH", "/v1/site", http.StatusForbidden},
		{WorkspaceID, "POST", "/v1/media", http.StatusForbidden},
		{WorkspaceID, "POST", "/v1/site/pages/x/preview/../publish", http.StatusForbidden},
		{uuid.New(), "PUT", page, http.StatusTeapot},
		{uuid.Nil, "POST", "/v1/session/demo", http.StatusTeapot},
	}
	for _, c := range cases {
		if got := call(c.ws, c.method, c.path); got != c.want {
			t.Errorf("%s %s (demo=%v) = %d, want %d", c.method, c.path, Is(c.ws), got, c.want)
		}
	}
}

// Наполнение проходит те же проверки, что сохранение и публикация, а slug демо продавцу недоступен.
func TestContent(t *testing.T) {
	for kind, list := range map[string][]map[string]any{"catalog": catalogBlocks, "product": productBlocks} {
		var bl []blocks.Block
		if err := json.Unmarshal(mustJSON(list), &bl); err != nil {
			t.Fatal(err)
		}
		if errs := blocks.Validate(kind, bl); len(errs) > 0 {
			t.Fatalf("%s: %v", kind, errs)
		}
	}
	if slug.Valid(Slug) {
		t.Fatal("slug демо должен быть зарезервирован")
	}
	seen := map[uuid.UUID]bool{}
	for _, it := range items {
		p := product(it)
		if seen[p.ID] || len(p.PhotoURLs) == 0 || !strings.HasPrefix(p.PhotoURLs[0], "data:image/svg+xml,") {
			t.Fatalf("товар %d: %+v", it.nm, p.ID)
		}
		seen[p.ID] = true
		if string(product(it).SourceHash) != string(p.SourceHash) {
			t.Fatal("хеш карточки должен быть постоянным — иначе каждый старт публикует витрину")
		}
	}
	if id("product", 1) != id("product", 1) || id("product", 1) == id("review", 1) {
		t.Fatal("id демо должны быть постоянными и разными по виду")
	}
}
