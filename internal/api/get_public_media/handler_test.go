package get_public_media

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/media"
)

type fake struct{}

func (fake) OpenPublic(_ context.Context, slug, _ string) (io.ReadCloser, string, error) {
	if slug != "sever" {
		return nil, "", usecase.ErrNotFound
	}
	return io.NopCloser(strings.NewReader("PNG")), "image/png", nil
}

func TestGetPublicMedia(t *testing.T) {
	for slug, want := range map[string]int{"sever": 200, "draft": 404} {
		w := httptest.NewRecorder()
		New(fake{}).Handle(w, httptest.NewRequest(http.MethodGet, "/", nil), slug, "x")
		if w.Code != want {
			t.Fatalf("%s = %d", slug, w.Code)
		}
		if want == 200 && !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
			t.Fatalf("cache = %s", w.Header().Get("Cache-Control"))
		}
	}
}
