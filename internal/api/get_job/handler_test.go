package get_job

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/jobs"
)

type fake struct {
	s     jobs.Status
	found bool
	err   error
	gotWS uuid.UUID
}

func (f *fake) Status(_ context.Context, ws, _ uuid.UUID) (jobs.Status, bool, error) {
	f.gotWS = ws
	return f.s, f.found, f.err
}

func TestGetJob(t *testing.T) {
	ws, id := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	call := func(f *fake, signedIn bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/v1/jobs/"+id.String(), nil)
		if signedIn {
			r = r.WithContext(auth.WithWorkspace(r.Context(), ws))
		}
		w := httptest.NewRecorder()
		New(f).Handle(w, r, id)
		return w
	}
	if w := call(&fake{}, false); w.Code != 401 {
		t.Fatalf("anon = %d", w.Code)
	}
	if w := call(&fake{}, true); w.Code != 404 {
		t.Fatalf("foreign = %d", w.Code)
	}
	if w := call(&fake{err: errors.New("db")}, true); w.Code != 500 {
		t.Fatalf("db = %d", w.Code)
	}

	done := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	f := &fake{found: true, s: jobs.Status{ID: id, Kind: "publish_site", State: "failed", Error: "нет товаров", CreatedAt: done, FinishedAt: &done}}
	w := call(f, true)
	var out map[string]any
	_ = json.NewDecoder(w.Body).Decode(&out)
	if w.Code != 200 || f.gotWS != ws || out["status"] != "failed" || out["error"] != "нет товаров" || out["finishedAt"] == nil {
		t.Fatalf("job = %d %v", w.Code, out)
	}
	out = nil
	_ = json.NewDecoder(call(&fake{found: true, s: jobs.Status{ID: id, State: "running"}}, true).Body).Decode(&out)
	if _, has := out["error"]; has {
		t.Fatalf("без ошибки поле не нужно: %v", out)
	}
}
