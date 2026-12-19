// Package media — загрузка своих картинок (логотип, баннер) и чтение их для кабинета и витрины.
package media

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/media"
	repo "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/media"
)

// Store — хранилище файлов (реализация — gateway/s3.Client).
type Store interface {
	Key(rel string) string
	Put(ctx context.Context, key, contentType string, body []byte) error
	Get(ctx context.Context, key string) (io.ReadCloser, string, error)
}

// Repo — учёт загрузок (реализация — repository/media.Repo).
type Repo interface {
	Save(ctx context.Context, u repo.Upload) error
	Key(ctx context.Context, workspaceID uuid.UUID, file string) (string, bool, error)
	PublicKey(ctx context.Context, slug, file string) (string, bool, error)
}

var (
	ErrNotConfigured = errors.New("media: storage not configured")
	ErrKind          = errors.New("media: unknown kind")
	ErrTooLarge      = errors.New("media: too large")
	ErrFormat        = errors.New("media: not png, jpeg or webp")
	ErrNotFound      = errors.New("media: not found")
)

type Service struct {
	Repo  Repo
	Store Store // nil — хранилище не настроено (нет S3_* в окружении)
}

// Upload проверяет картинку (назначение, размер, формат по сигнатуре) и кладёт её в хранилище
// под именем <sha256>.<ext>; повторная загрузка той же картинки возвращает то же имя.
func (s *Service) Upload(ctx context.Context, workspaceID uuid.UUID, kind media.Kind, data []byte) (string, error) {
	limit, ok := media.MaxBytes[kind]
	switch {
	case s.Store == nil:
		return "", ErrNotConfigured
	case !ok:
		return "", ErrKind
	case len(data) > limit:
		return "", fmt.Errorf("%w: больше %d МБ", ErrTooLarge, limit>>20)
	}
	f, ok := media.Detect(data)
	if !ok {
		return "", ErrFormat
	}
	file := media.File(data, f)
	key := s.Store.Key("workspaces/" + workspaceID.String() + "/media/" + file)
	if err := s.Store.Put(ctx, key, f.Mime, data); err != nil {
		return "", err
	}
	return file, s.Repo.Save(ctx, repo.Upload{WorkspaceID: workspaceID, File: file, Key: key, Mime: f.Mime, Bytes: len(data)})
}

// Open — картинка пространства для кабинета.
func (s *Service) Open(ctx context.Context, workspaceID uuid.UUID, file string) (io.ReadCloser, string, error) {
	return s.open(ctx, file, func() (string, bool, error) { return s.Repo.Key(ctx, workspaceID, file) })
}

// OpenPublic — картинка опубликованной витрины (для wbsite-storefront).
func (s *Service) OpenPublic(ctx context.Context, slug, file string) (io.ReadCloser, string, error) {
	return s.open(ctx, file, func() (string, bool, error) { return s.Repo.PublicKey(ctx, slug, file) })
}

func (s *Service) open(ctx context.Context, file string, find func() (string, bool, error)) (io.ReadCloser, string, error) {
	if !media.FilePattern.MatchString(file) {
		return nil, "", ErrNotFound
	}
	if s.Store == nil {
		return nil, "", ErrNotConfigured
	}
	key, ok, err := find()
	if err != nil {
		return nil, "", err
	}
	if !ok {
		return nil, "", ErrNotFound
	}
	body, _, err := s.Store.Get(ctx, key)
	if err != nil {
		return nil, "", err
	}
	return body, media.Mime(file), nil
}
