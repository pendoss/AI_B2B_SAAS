package update_page

// Хендлер зависит от интерфейса Pages, поэтому проверяется без базы.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/blocks"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/sites"
	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/sites"
)

type fakePages struct {
	got  []blocks.Block
	page sites.Page
	err  error
}

func (f *fakePages) SavePage(_ context.Context, _, _ uuid.UUID, list []blocks.Block) (sites.Page, error) {
	f.got = list
	return f.page, f.err
}

func TestUpdatePage(t *testing.T) {
	ws, id := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	call := func(f *fakePages, body string, signedIn bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPut, "/v1/site/pages/"+id.String(), strings.NewReader(body))
		if signedIn {
			r = r.WithContext(auth.WithWorkspace(r.Context(), ws))
		}
		w := httptest.NewRecorder()
		New(f).Handle(w, r, id)
		return w
	}

	if w := call(&fakePages{}, `{"blocks":[]}`, false); w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous = %d", w.Code)
	}
	for _, body := range []string{`{`, `{}`, `{"blocks":{}}`} {
		if w := call(&fakePages{}, body, true); w.Code != http.StatusBadRequest {
			t.Fatalf("body %s = %d", body, w.Code)
		}
	}
	if w := call(&fakePages{err: usecase.ErrPageNotFound}, `{"blocks":[]}`, true); w.Code != http.StatusNotFound {
		t.Fatalf("not found = %d", w.Code)
	}

	invalid := blocks.Errors{{BlockID: "b", Field: "heading", Message: "Не длиннее 80 символов"}, {Message: "На странице больше 30 блоков"}}
	w := call(&fakePages{err: invalid}, `{"blocks":[]}`, true)
	var p api.Problem
	_ = json.NewDecoder(w.Body).Decode(&p)
	if w.Code != http.StatusUnprocessableEntity || p.Errors == nil || len(*p.Errors) != 2 ||
		*(*p.Errors)[0].BlockId != "b" || *(*p.Errors)[0].Field != "heading" || (*p.Errors)[1].BlockId != nil {
		t.Fatalf("invalid = %d %+v", w.Code, p)
	}

	saved := sites.Page{ID: id, Kind: "catalog", Path: "/", Title: "Север", UpdatedAt: time.Now(),
		Blocks: json.RawMessage(`[{"id":"t","type":"text","v":1,"props":{"body":"Привет"}},{"id":"h","type":"header","v":1}]`)}
	f := &fakePages{page: saved}
	w = call(f, `{"blocks":[{"id":"t","type":"text","v":1,"props":{"body":"Привет","align":"center"}}]}`, true)
	var out api.Page
	_ = json.NewDecoder(w.Body).Decode(&out)
	if w.Code != http.StatusOK || len(f.got) != 1 || f.got[0].Props["align"] != "center" {
		t.Fatalf("ok = %d, got %+v", w.Code, f.got)
	}
	if len(out.Blocks) != 2 || out.Blocks[0].Props["body"] != "Привет" || out.Blocks[1].Props == nil {
		t.Fatalf("out = %+v", out)
	}
}
