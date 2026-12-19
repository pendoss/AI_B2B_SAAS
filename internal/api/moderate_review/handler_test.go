package moderate_review

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/reviews"
)

type fakeModerator struct {
	called bool
	ws, id uuid.UUID
	status string
	pinned bool
	found  bool
	err    error
}

func (f *fakeModerator) Moderate(_ context.Context, ws, id uuid.UUID, status string, pinned bool) (reviews.Review, bool, error) {
	f.called, f.ws, f.id, f.status, f.pinned = true, ws, id, status, pinned
	return reviews.Review{ID: id, Rating: 4, Status: status, Pinned: pinned}, f.found, f.err
}

func TestModerateReview(t *testing.T) {
	ws, id := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	call := func(f *fakeModerator, signedIn bool, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPatch, "/v1/reviews/"+id.String(), strings.NewReader(body))
		if signedIn {
			r = r.WithContext(auth.WithWorkspace(r.Context(), ws))
		}
		w := httptest.NewRecorder()
		New(f).Handle(w, r, id)
		return w
	}

	if w := call(&fakeModerator{}, false, `{"status":"shown"}`); w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous = %d", w.Code)
	}
	for _, body := range []string{`{}`, `{"status":"pending"}`, `nope`, `{"status":"hidden","pinned":true}`} {
		f := &fakeModerator{found: true}
		if w := call(f, true, body); w.Code != http.StatusBadRequest || f.called {
			t.Fatalf("%s = %d, called %v", body, w.Code, f.called)
		}
	}
	if w := call(&fakeModerator{}, true, `{"status":"shown"}`); w.Code != http.StatusNotFound {
		t.Fatalf("not found = %d", w.Code)
	}
	if w := call(&fakeModerator{err: errors.New("db down")}, true, `{"status":"shown"}`); w.Code != http.StatusInternalServerError {
		t.Fatalf("db error = %d", w.Code)
	}

	f := &fakeModerator{found: true}
	w := call(f, true, `{"status":"shown","pinned":true}`)
	if w.Code != http.StatusOK || f.ws != ws || f.id != id || f.status != "shown" || !f.pinned {
		t.Fatalf("ok = %d, %+v", w.Code, f)
	}
	if !strings.Contains(w.Body.String(), `"status":"shown"`) || !strings.Contains(w.Body.String(), `"pinned":true`) {
		t.Fatalf("body = %s", w.Body)
	}
	f = &fakeModerator{found: true}
	if call(f, true, `{"status":"hidden"}`); f.status != "hidden" || f.pinned {
		t.Fatalf("hide = %+v", f)
	}
}
