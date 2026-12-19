package preview_page

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/blocks"
	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/publishing"
)

type fakePreviewer struct {
	ws, page uuid.UUID
	list     []blocks.Block
	nmID     int64
	err      error
}

func (f *fakePreviewer) Preview(_ context.Context, ws, page uuid.UUID, list []blocks.Block, nmID int64) (blocks.Doc, error) {
	f.ws, f.page, f.list, f.nmID = ws, page, list, nmID
	return blocks.Doc{Schema: blocks.PageSchema, Blocks: []blocks.Rendered{}}, f.err
}

func TestPreviewPage(t *testing.T) {
	ws, id := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	call := func(f *fakePreviewer, signedIn bool, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/v1/site/pages/"+id.String()+"/preview", strings.NewReader(body))
		if signedIn {
			r = r.WithContext(auth.WithWorkspace(r.Context(), ws))
		}
		w := httptest.NewRecorder()
		New(f).Handle(w, r, id)
		return w
	}
	ok := `{"blocks":[{"id":"r","type":"reviews","v":1,"props":{}}],"nmId":101}`
	cases := []struct {
		name     string
		f        *fakePreviewer
		signedIn bool
		body     string
		code     int
	}{
		{"без входа", &fakePreviewer{}, false, ok, http.StatusUnauthorized},
		{"нет blocks", &fakePreviewer{}, true, `{}`, http.StatusBadRequest},
		{"битый JSON", &fakePreviewer{}, true, `{`, http.StatusBadRequest},
		{"чужая страница", &fakePreviewer{err: usecase.ErrNotFound}, true, ok, http.StatusNotFound},
		{"нет видимых товаров", &fakePreviewer{err: usecase.ErrNoProducts}, true, ok, http.StatusConflict},
		{"ошибка базы", &fakePreviewer{err: errors.New("db down")}, true, ok, http.StatusInternalServerError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if w := call(c.f, c.signedIn, c.body); w.Code != c.code {
				t.Fatalf("code = %d, want %d: %s", w.Code, c.code, w.Body)
			}
		})
	}
	f := &fakePreviewer{}
	w := call(f, true, ok)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"schema":"wbsite.page/1"`) {
		t.Fatalf("ok = %d %s", w.Code, w.Body)
	}
	if f.ws != ws || f.page != id || f.nmID != 101 || len(f.list) != 1 || f.list[0].Type != "reviews" {
		t.Fatalf("call = %+v", f)
	}
}
