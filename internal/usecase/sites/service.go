// Package sites — сценарии конструктора: прочитать витрину, сохранить черновик страницы.
package sites

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/blocks"
	repo "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/sites"
)

// Repo — хранилище витрин (реализация — repository/sites.Repo).
type Repo interface {
	Get(ctx context.Context, workspaceID uuid.UUID) (repo.Site, error)
	PageKind(ctx context.Context, workspaceID, pageID uuid.UUID) (string, bool, error)
	SaveBlocks(ctx context.Context, workspaceID, pageID uuid.UUID, blocks []byte) (repo.Page, bool, error)
	MissingNmIDs(ctx context.Context, workspaceID uuid.UUID, nmIDs []int64) ([]int64, error)
	SetTheme(ctx context.Context, workspaceID uuid.UUID, theme []byte) error
	MissingMedia(ctx context.Context, workspaceID uuid.UUID, files []string) ([]string, error)
}

var (
	ErrPageNotFound = errors.New("sites: page not found")
	// ErrBadAccent — цвет не в формате #rrggbb.
	ErrBadAccent = errors.New("sites: unknown accent")
)

type Service struct{ Repo Repo }

func (s *Service) Site(ctx context.Context, workspaceID uuid.UUID) (repo.Site, error) {
	return s.Repo.Get(ctx, workspaceID)
}

// SetAccent меняет цвет магазина (#rrggbb) и возвращает витрину после правки.
func (s *Service) SetAccent(ctx context.Context, workspaceID uuid.UUID, accent string) (repo.Site, error) {
	if !blocks.ValidAccent(accent) {
		return repo.Site{}, ErrBadAccent
	}
	accent = strings.ToLower(accent)
	theme, err := json.Marshal(map[string]string{"accent": accent})
	if err != nil {
		return repo.Site{}, err
	}
	if err := s.Repo.SetTheme(ctx, workspaceID, theme); err != nil {
		return repo.Site{}, err
	}
	return s.Repo.Get(ctx, workspaceID)
}

// SavePage проверяет блоки (форма, правила страницы, свои товары) и сохраняет черновик.
// Ошибки проверки — blocks.Errors, чужая или несуществующая страница — ErrPageNotFound.
func (s *Service) SavePage(ctx context.Context, workspaceID, pageID uuid.UUID, list []blocks.Block) (repo.Page, error) {
	kind, ok, err := s.Repo.PageKind(ctx, workspaceID, pageID)
	if err != nil {
		return repo.Page{}, err
	}
	if !ok {
		return repo.Page{}, ErrPageNotFound
	}
	errs := blocks.Validate(kind, list)
	missing, err := s.Repo.MissingNmIDs(ctx, workspaceID, blocks.NmIDs(list))
	if err != nil {
		return repo.Page{}, err
	}
	errs = append(errs, blocks.ForeignProducts(list, missing)...)
	gone, err := s.Repo.MissingMedia(ctx, workspaceID, blocks.MediaFiles(list))
	if err != nil {
		return repo.Page{}, err
	}
	errs = append(errs, blocks.ForeignMedia(list, gone)...)
	if len(errs) > 0 {
		return repo.Page{}, errs
	}
	raw, err := document(list)
	if err != nil {
		return repo.Page{}, err
	}
	p, ok, err := s.Repo.SaveBlocks(ctx, workspaceID, pageID, raw)
	if err != nil {
		return repo.Page{}, err
	}
	if !ok {
		return repo.Page{}, ErrPageNotFound // страницу удалили между проверкой и записью
	}
	return p, nil
}

// document — блоки страницы в JSON для хранения; props всегда объект, даже пустой.
func document(list []blocks.Block) ([]byte, error) {
	for i := range list {
		if list[i].Props == nil {
			list[i].Props = map[string]any{}
		}
	}
	return json.Marshal(list)
}
