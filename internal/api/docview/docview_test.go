package docview

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/publishing"
)

func TestWrite(t *testing.T) {
	call := func(etag string, body []byte, err error, ifNone string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/public/v1/sites/sever", nil)
		if ifNone != "" {
			r.Header.Set("If-None-Match", ifNone)
		}
		w := httptest.NewRecorder()
		Write(w, r, etag, body, err)
		return w
	}
	w := call(`"v1"`, []byte(`{"schema":"wbsite.site/1"}`), nil, "")
	if w.Code != 200 || w.Header().Get("ETag") != `"v1"` || w.Body.String() != `{"schema":"wbsite.site/1"}` ||
		w.Header().Get("Content-Type") != "application/json" || w.Header().Get("Cache-Control") == "" {
		t.Fatalf("200: %d %v %s", w.Code, w.Header(), w.Body)
	}
	if w := call(`"v1"`, []byte(`{}`), nil, `"v1"`); w.Code != 304 || w.Body.Len() != 0 {
		t.Fatalf("304: %d %s", w.Code, w.Body)
	}
	if w := call(`"v2"`, []byte(`{}`), nil, `"v1"`); w.Code != 200 {
		t.Fatalf("other etag: %d", w.Code)
	}
	if w := call("", nil, usecase.ErrNotFound, ""); w.Code != 404 || w.Header().Get("ETag") != "" {
		t.Fatalf("404: %d", w.Code)
	}
	if w := call("", nil, errors.New("db"), ""); w.Code != 500 {
		t.Fatalf("500: %d", w.Code)
	}
}
