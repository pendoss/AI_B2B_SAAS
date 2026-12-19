package upload_media

import (
	"bytes"
	"context"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/media"
	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/media"
)

type fake struct {
	kind media.Kind
	data []byte
	err  error
}

func (f *fake) Upload(_ context.Context, _ uuid.UUID, kind media.Kind, data []byte) (string, error) {
	f.kind, f.data = kind, data
	return strings.Repeat("a", 64) + ".png", f.err
}

func form(kind string, file []byte, withFile bool) (*bytes.Buffer, string) {
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	_ = w.WriteField("kind", kind)
	if withFile {
		part, _ := w.CreateFormFile("file", "logo.png")
		_, _ = part.Write(file)
	}
	_ = w.Close()
	return &b, w.FormDataContentType()
}

func TestUploadMedia(t *testing.T) {
	call := func(f *fake, signedIn bool, body *bytes.Buffer, ctype string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/v1/media", body)
		r.Header.Set("Content-Type", ctype)
		if signedIn {
			r = r.WithContext(auth.WithWorkspace(r.Context(), uuid.Must(uuid.NewV7())))
		}
		w := httptest.NewRecorder()
		New(f).Handle(w, r)
		return w
	}
	ok := func() (*bytes.Buffer, string) { return form("logo", []byte("\x89PNG..."), true) }
	cases := []struct {
		name     string
		f        *fake
		signedIn bool
		body     func() (*bytes.Buffer, string)
		want     int
	}{
		{"без сессии", &fake{}, false, ok, 401},
		{"не форма", &fake{}, true, func() (*bytes.Buffer, string) { return bytes.NewBufferString("{}"), "application/json" }, 400},
		{"нет файла", &fake{}, true, func() (*bytes.Buffer, string) { return form("logo", nil, false) }, 400},
		{"больше предела формы", &fake{}, true, func() (*bytes.Buffer, string) { return form("banner", make([]byte, 6<<20), true) }, 413},
		{"назначение", &fake{err: usecase.ErrKind}, true, ok, 400},
		{"предел назначения", &fake{err: usecase.ErrTooLarge}, true, ok, 413},
		{"не картинка", &fake{err: usecase.ErrFormat}, true, ok, 415},
		{"нет хранилища", &fake{err: usecase.ErrNotConfigured}, true, ok, 503},
		{"сбой", &fake{err: errors.New("s3")}, true, ok, 500},
		{"загружено", &fake{}, true, ok, 201},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			body, ctype := c.body()
			if w := call(c.f, c.signedIn, body, ctype); w.Code != c.want {
				t.Fatalf("code = %d, want %d: %s", w.Code, c.want, w.Body)
			}
		})
	}
	f := &fake{}
	body, ctype := ok()
	w := call(f, true, body, ctype)
	if f.kind != media.Logo || string(f.data) != "\x89PNG..." || !strings.Contains(w.Body.String(), `"file":"`+strings.Repeat("a", 64)+`.png"`) {
		t.Fatalf("upload: %s %q %s", f.kind, f.data, w.Body)
	}
}
