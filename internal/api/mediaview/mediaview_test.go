package mediaview

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/media"
)

func TestWrite(t *testing.T) {
	call := func(body io.ReadCloser, err error) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		Write(w, httptest.NewRequest(http.MethodGet, "/", nil), body, "image/png", err, "public, max-age=60")
		return w
	}
	w := call(io.NopCloser(strings.NewReader("PNG")), nil)
	if w.Code != 200 || w.Body.String() != "PNG" || w.Header().Get("Content-Type") != "image/png" ||
		w.Header().Get("Cache-Control") != "public, max-age=60" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("200: %d %v", w.Code, w.Header())
	}
	for err, want := range map[error]int{usecase.ErrNotFound: 404, usecase.ErrNotConfigured: 404, errors.New("s3"): 500} {
		if w := call(nil, err); w.Code != want {
			t.Errorf("%v: %d", err, w.Code)
		}
	}
}
