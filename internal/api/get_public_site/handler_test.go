package get_public_site

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/publishing"
)

type fake struct{ slug string }

func (f *fake) Public(_ context.Context, slug string) (string, []byte, error) {
	f.slug = slug
	if slug != "sever" {
		return "", nil, usecase.ErrNotFound
	}
	return `"v"`, []byte(`{}`), nil
}

func TestGetPublicSite(t *testing.T) {
	f := &fake{}
	for slug, want := range map[string]int{"sever": 200, "draft-shop": 404} {
		w := httptest.NewRecorder()
		New(f).Handle(w, httptest.NewRequest(http.MethodGet, "/public/v1/sites/"+slug, nil), slug)
		if w.Code != want || f.slug != slug {
			t.Fatalf("%s: %d", slug, w.Code)
		}
	}
}
