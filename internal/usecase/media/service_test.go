package media

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/media"
	repo "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/media"
)

type fakeStore struct {
	put    map[string][]byte
	putErr error
}

func (f *fakeStore) Key(rel string) string { return "env/test/" + rel }
func (f *fakeStore) Put(_ context.Context, key, _ string, body []byte) error {
	if f.putErr != nil {
		return f.putErr
	}
	f.put[key] = body
	return nil
}
func (f *fakeStore) Get(_ context.Context, key string) (io.ReadCloser, string, error) {
	b, ok := f.put[key]
	if !ok {
		return nil, "", errors.New("no object")
	}
	return io.NopCloser(strings.NewReader(string(b))), "application/octet-stream", nil
}

type fakeRepo struct {
	saved []repo.Upload
	keys  map[string]string // file → key
	pub   map[string]string // slug/file → key
}

func (f *fakeRepo) Save(_ context.Context, u repo.Upload) error {
	f.saved = append(f.saved, u)
	f.keys[u.File] = u.Key
	return nil
}
func (f *fakeRepo) Key(_ context.Context, _ uuid.UUID, file string) (string, bool, error) {
	k, ok := f.keys[file]
	return k, ok, nil
}
func (f *fakeRepo) PublicKey(_ context.Context, slug, file string) (string, bool, error) {
	k, ok := f.pub[slug+"/"+file]
	return k, ok, nil
}

var png = []byte("\x89PNG\r\n\x1a\n" + "pixels")

func TestUpload(t *testing.T) {
	ctx, ws := context.Background(), uuid.Must(uuid.NewV7())
	st, r := &fakeStore{put: map[string][]byte{}}, &fakeRepo{keys: map[string]string{}}
	s := &Service{Repo: r, Store: st}

	file, err := s.Upload(ctx, ws, media.Banner, png)
	if err != nil || !media.FilePattern.MatchString(file) || !strings.HasSuffix(file, ".png") {
		t.Fatalf("upload: %q %v", file, err)
	}
	key := "env/test/workspaces/" + ws.String() + "/media/" + file
	if string(st.put[key]) != string(png) || r.saved[0].Key != key || r.saved[0].Mime != "image/png" || r.saved[0].Bytes != len(png) {
		t.Fatalf("stored: %v %+v", st.put, r.saved)
	}
	if again, _ := s.Upload(ctx, ws, media.Banner, png); again != file {
		t.Fatalf("та же картинка — то же имя: %s", again)
	}

	cases := []struct {
		name string
		svc  *Service
		kind media.Kind
		data []byte
		want error
	}{
		{"хранилище не настроено", &Service{Repo: r}, media.Logo, png, ErrNotConfigured},
		{"неизвестное назначение", s, "avatar", png, ErrKind},
		{"логотип больше 2 МБ", s, media.Logo, append(append([]byte{}, png...), make([]byte, 2<<20)...), ErrTooLarge},
		{"svg", s, media.Logo, []byte(`<svg onload="alert(1)"/>`), ErrFormat},
		{"сбой хранилища", &Service{Repo: r, Store: &fakeStore{put: map[string][]byte{}, putErr: errors.New("s3 down")}}, media.Logo, png, nil},
	}
	for _, c := range cases {
		_, err := c.svc.Upload(ctx, ws, c.kind, c.data)
		if c.want == nil && err == nil || c.want != nil && !errors.Is(err, c.want) {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	// Баннер до 5 МБ проходит там, где логотип уже нельзя.
	if _, err := s.Upload(ctx, ws, media.Banner, append(append([]byte{}, png...), make([]byte, 3<<20)...)); err != nil {
		t.Fatalf("баннер 3 МБ: %v", err)
	}
}

func TestOpen(t *testing.T) {
	ctx, ws := context.Background(), uuid.Must(uuid.NewV7())
	st, r := &fakeStore{put: map[string][]byte{}}, &fakeRepo{keys: map[string]string{}, pub: map[string]string{}}
	s := &Service{Repo: r, Store: st}
	file, _ := s.Upload(ctx, ws, media.Logo, png)
	r.pub["sever/"+file] = r.keys[file]

	body, mime, err := s.Open(ctx, ws, file)
	if err != nil || mime != "image/png" {
		t.Fatalf("open: %v %s", err, mime)
	}
	body.Close()
	if body, _, err := s.OpenPublic(ctx, "sever", file); err != nil {
		t.Fatalf("public: %v", err)
	} else {
		body.Close()
	}
	for _, c := range []struct {
		name string
		open func() error
		want error
	}{
		{"чужая витрина", func() error { _, _, err := s.OpenPublic(ctx, "other", file); return err }, ErrNotFound},
		{"путь вместо имени", func() error { _, _, err := s.Open(ctx, ws, "../../secret"); return err }, ErrNotFound},
		{"нет в пространстве", func() error { _, _, err := s.Open(ctx, ws, strings.Repeat("b", 64)+".png"); return err }, ErrNotFound},
		{"без хранилища", func() error { _, _, err := (&Service{Repo: r}).Open(ctx, ws, file); return err }, ErrNotConfigured},
	} {
		if err := c.open(); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", c.name, err)
		}
	}
}
