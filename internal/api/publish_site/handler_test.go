package publish_site

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/blocks"
	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/publishing"
)

type fake struct {
	id  uuid.UUID
	err error
}

func (f fake) Request(context.Context, uuid.UUID) (uuid.UUID, error) { return f.id, f.err }

func TestPublishSite(t *testing.T) {
	ws, job := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	call := func(f fake, signedIn bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/v1/site/publish", nil)
		if signedIn {
			r = r.WithContext(auth.WithWorkspace(r.Context(), ws))
		}
		w := httptest.NewRecorder()
		New(f).Handle(w, r)
		return w
	}
	invalid := usecase.Invalid{{Page: "product", FieldError: blocks.FieldError{BlockID: "info", Field: "x", Message: "m"}}, {FieldError: blocks.FieldError{Message: "нет товаров"}}}
	for _, c := range []struct {
		name     string
		f        fake
		signedIn bool
		want     int
	}{
		{"без сессии", fake{}, false, 401},
		{"правила", fake{err: invalid}, true, 422},
		{"занято", fake{err: usecase.ErrBusy}, true, 503},
		{"сбой", fake{err: errors.New("db")}, true, 500},
		{"поставлено", fake{id: job}, true, 202},
	} {
		t.Run(c.name, func(t *testing.T) {
			if w := call(c.f, c.signedIn); w.Code != c.want {
				t.Fatalf("code = %d, want %d", w.Code, c.want)
			}
		})
	}

	var out map[string]any
	_ = json.NewDecoder(call(fake{id: job}, true).Body).Decode(&out)
	if out["jobId"] != job.String() {
		t.Fatalf("out = %v", out)
	}
	_ = json.NewDecoder(call(fake{err: invalid}, true).Body).Decode(&out)
	errs := out["errors"].([]any)
	first := errs[0].(map[string]any)
	if len(errs) != 2 || first["page"] != "product" || first["blockId"] != "info" || first["field"] != "x" {
		t.Fatalf("errors = %v", errs)
	}
	if _, has := errs[1].(map[string]any)["page"]; has {
		t.Fatalf("правило витрины без страницы: %v", errs[1])
	}
}
