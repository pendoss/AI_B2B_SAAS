package get_site

// Хендлер зависит от интерфейса Sites, поэтому проверяется без базы.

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
)

type stubSites struct {
	site sites.Site
	err  error
}

func (s stubSites) Site(context.Context, uuid.UUID) (sites.Site, error) { return s.site, s.err }

func TestGetSite(t *testing.T) {
	call := func(s stubSites, signedIn bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/v1/site", nil)
		if signedIn {
			r = r.WithContext(auth.WithWorkspace(r.Context(), uuid.Must(uuid.NewV7())))
		}
		w := httptest.NewRecorder()
		New(s, "https://wbsite.larek.tech").Handle(w, r)
		return w
	}
	page := func(blocks string) sites.Page {
		return sites.Page{ID: uuid.Must(uuid.NewV7()), Kind: "catalog", Path: "/", Title: "Север", Blocks: []byte(blocks)}
	}

	if w := call(stubSites{}, false); w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous = %d", w.Code)
	}
	if w := call(stubSites{err: errors.New("db down")}, true); w.Code != http.StatusInternalServerError {
		t.Fatalf("db error = %d", w.Code)
	}
	// Битый конфиг блоков в базе: 500, а не половина страницы.
	broken := stubSites{site: sites.Site{Slug: "sever", Status: "draft", Pages: []sites.Page{page(`{"not":"a list"}`)}}}
	if w := call(broken, true); w.Code != http.StatusInternalServerError {
		t.Fatalf("broken blocks = %d", w.Code)
	}

	type out struct {
		Slug   string  `json:"slug"`
		Status string  `json:"status"`
		URL    *string `json:"url"`
		Pages  []struct {
			Kind   string `json:"kind"`
			Blocks []struct {
				ID    string          `json:"id"`
				Props json.RawMessage `json:"props"`
			} `json:"blocks"`
		} `json:"pages"`
	}
	decode := func(w *httptest.ResponseRecorder) out {
		t.Helper()
		var o out
		if err := json.Unmarshal(w.Body.Bytes(), &o); err != nil || w.Code != http.StatusOK {
			t.Fatalf("code = %d, err = %v, body = %s", w.Code, err, w.Body)
		}
		return o
	}

	draft := decode(call(stubSites{site: sites.Site{Slug: "sever", Status: "draft", Pages: []sites.Page{
		page(`[{"id":"header","type":"header","v":1}]`), page(``),
	}}}, true))
	if draft.URL != nil {
		t.Fatalf("у черновика не должно быть адреса: %v", *draft.URL)
	}
	// props всегда объект, пустая страница отдается пустым списком блоков.
	if len(draft.Pages) != 2 || string(draft.Pages[0].Blocks[0].Props) != "{}" || draft.Pages[1].Blocks == nil || len(draft.Pages[1].Blocks) != 0 {
		t.Fatalf("pages = %+v", draft.Pages)
	}

	published := decode(call(stubSites{site: sites.Site{Slug: "sever", Status: "published"}}, true))
	if published.URL == nil || *published.URL != "https://wbsite.larek.tech/s/sever" || len(published.Pages) != 0 {
		t.Fatalf("published = %+v", published)
	}
}
