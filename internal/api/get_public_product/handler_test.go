package get_public_product

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/publishing"
)

type fake struct{}

func (fake) PublicProduct(_ context.Context, slug string, nm int64) (string, []byte, error) {
	if slug != "sever" || nm != 101 {
		return "", nil, usecase.ErrNotFound
	}
	return `"v"`, []byte(`{"schema":"wbsite.page/1"}`), nil
}

func TestGetPublicProduct(t *testing.T) {
	for _, c := range []struct {
		nm   int64
		want int
	}{{101, 200}, {102, 404}} {
		w := httptest.NewRecorder()
		New(fake{}).Handle(w, httptest.NewRequest(http.MethodGet, "/", nil), "sever", c.nm)
		if w.Code != c.want {
			t.Fatalf("%d: %d", c.nm, w.Code)
		}
	}
}
