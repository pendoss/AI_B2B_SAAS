// Package products — правки продавца к товарам из кабинета: видимость товара и его отзывов на витрине (ФТ-6).
package products

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
)

// Overrides — правки продавца (реализация — repository/overrides.Repo).
type Overrides interface {
	SetVisible(ctx context.Context, workspaceID, productID uuid.UUID, visible bool) (status string, written, found bool, err error)
	SetReviewsVisible(ctx context.Context, workspaceID, productID uuid.UUID, visible bool) (found bool, err error)
	SetVisibleMany(ctx context.Context, workspaceID uuid.UUID, ids []uuid.UUID, visible bool) (int, error)
}

// Reader — товар с применёнными правками (реализация — repository/catalog.Repo).
type Reader interface {
	Get(ctx context.Context, workspaceID, id uuid.UUID) (catalog.Detail, bool, error)
}

var (
	ErrNotFound = errors.New("products: not found")
	// ErrArchived — товар убран с WB, показать его на витрине нельзя.
	ErrArchived = errors.New("products: archived")
)

type Service struct {
	Overrides Overrides
	Catalog   Reader
}

// SetVisible показывает или скрывает товар и возвращает его после правки.
// Чужой или несуществующий товар — ErrNotFound, показать архивный — ErrArchived.
func (s *Service) SetVisible(ctx context.Context, workspaceID, productID uuid.UUID, visible bool) (catalog.Detail, error) {
	status, written, found, err := s.Overrides.SetVisible(ctx, workspaceID, productID, visible)
	if err != nil {
		return catalog.Detail{}, err
	}
	if !found {
		return catalog.Detail{}, ErrNotFound
	}
	if !written && status == "archived" {
		return catalog.Detail{}, ErrArchived
	}
	return s.get(ctx, workspaceID, productID)
}

// SetReviewsVisible включает или выключает отзывы товара на витрине и возвращает товар после правки.
func (s *Service) SetReviewsVisible(ctx context.Context, workspaceID, productID uuid.UUID, visible bool) (catalog.Detail, error) {
	found, err := s.Overrides.SetReviewsVisible(ctx, workspaceID, productID, visible)
	if err != nil {
		return catalog.Detail{}, err
	}
	if !found {
		return catalog.Detail{}, ErrNotFound
	}
	return s.get(ctx, workspaceID, productID)
}

func (s *Service) get(ctx context.Context, workspaceID, productID uuid.UUID) (catalog.Detail, error) {
	d, found, err := s.Catalog.Get(ctx, workspaceID, productID)
	if err != nil {
		return catalog.Detail{}, err
	}
	if !found {
		return catalog.Detail{}, ErrNotFound // товар удалили между записью и чтением
	}
	return d, nil
}

// SetVisibleMany меняет видимость товаров; ids == nil — всех товаров пространства.
// Возвращает, у скольких товаров видимость изменилась.
func (s *Service) SetVisibleMany(ctx context.Context, workspaceID uuid.UUID, ids []uuid.UUID, visible bool) (int, error) {
	if ids != nil && len(ids) == 0 {
		return 0, nil
	}
	return s.Overrides.SetVisibleMany(ctx, workspaceID, ids, visible)
}
