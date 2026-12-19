package get_media

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
)

type fake struct{ ws uuid.UUID }

func (f *fake) Open(_ context.Context, ws uuid.UUID, _ string) (io.ReadCloser, string, error) {
	f.ws = ws
	return io.NopCloser(strings.NewReader("PNG")), "image/png", nil
}

func TestGetMedia(t *testing.T) {
	ws := uuid.Must(uuid.NewV7())
	w := httptest.NewRecorder()
	New(&fake{}).Handle(w, httptest.NewRequest(http.MethodGet, "/", nil), "x")
	if w.Code != 401 {
		t.Fatalf("anon = %d", w.Code)
	}
	f := &fake{}
	w = httptest.NewRecorder()
	New(f).Handle(w, httptest.NewRequest(http.MethodGet, "/", nil).WithContext(auth.WithWorkspace(context.Background(), ws)), "x")
	if w.Code != 200 || f.ws != ws || !strings.HasPrefix(w.Header().Get("Cache-Control"), "private") {
		t.Fatalf("ok = %d %v", w.Code, w.Header())
	}
}
