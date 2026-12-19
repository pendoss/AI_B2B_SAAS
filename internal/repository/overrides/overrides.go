// Package overrides — правки продавца к товарам (product_overrides). Пишет сюда только
// кабинет; импорт эти строки не трогает (БП-4). Нет строки — товар скрыт с витрины, его отзывы не выключены.
package overrides

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.k.larek.tech/larek-tech/platform/go/db"
)

type Repo struct{ db *db.DB }

func New(d *db.DB) *Repo { return &Repo{db: d} }

// SetVisible показывает или скрывает товар пространства. Принадлежность проверяется по
// products.workspace_id в том же запросе. Архивный товар не показывается: written = false.
// found = false — товара нет или он чужой.
func (r *Repo) SetVisible(ctx context.Context, workspaceID, productID uuid.UUID, visible bool) (status string, written, found bool, err error) {
	err = r.db.Conn(ctx).QueryRow(ctx, `-- name: SetProductVisible
		WITH p AS (
			SELECT id, status FROM products WHERE workspace_id = $1 AND id = $2
		), up AS (
			INSERT INTO product_overrides (product_id, is_visible)
			SELECT id, $3::boolean FROM p WHERE NOT $3::boolean OR status = 'active'
			ON CONFLICT (product_id) DO UPDATE SET is_visible = EXCLUDED.is_visible, updated_at = now()
			RETURNING product_id
		)
		SELECT p.status, EXISTS (SELECT 1 FROM up) FROM p`, workspaceID, productID, visible).Scan(&status, &written)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, false, nil
	}
	if err != nil {
		return "", false, false, err
	}
	return status, written, true, nil
}

// SetReviewsVisible включает или выключает отзывы товара на витрине; видимость самого товара
// не меняется. found = false — товара нет или он чужой.
func (r *Repo) SetReviewsVisible(ctx context.Context, workspaceID, productID uuid.UUID, visible bool) (found bool, err error) {
	tag, err := r.db.Conn(ctx).Exec(ctx, `-- name: SetProductReviewsVisible
		INSERT INTO product_overrides (product_id, reviews_visible)
		SELECT id, $3 FROM products WHERE workspace_id = $1 AND id = $2
		ON CONFLICT (product_id) DO UPDATE SET reviews_visible = EXCLUDED.reviews_visible, updated_at = now()`,
		workspaceID, productID, visible)
	return tag.RowsAffected() > 0, err
}

// SetVisibleMany меняет видимость товаров пространства: ids == nil — всех. Чужие id
// пропускаются, архивные не показываются. Возвращает, у скольких товаров видимость изменилась:
// повторный вызов с тем же значением даёт 0.
func (r *Repo) SetVisibleMany(ctx context.Context, workspaceID uuid.UUID, ids []uuid.UUID, visible bool) (int, error) {
	var filter any // NULL — все товары пространства
	if ids != nil {
		filter = ids
	}
	c := r.db.Conn(ctx)
	if visible {
		tag, err := c.Exec(ctx, `-- name: ShowProducts
			INSERT INTO product_overrides (product_id, is_visible)
			SELECT p.id, true FROM products p
			WHERE p.workspace_id = $1 AND p.status = 'active' AND ($2::uuid[] IS NULL OR p.id = ANY ($2))
			ON CONFLICT (product_id) DO UPDATE SET is_visible = true, updated_at = now()
			WHERE NOT product_overrides.is_visible`, workspaceID, filter)
		return int(tag.RowsAffected()), err
	}
	// Скрыть: строки нет — товар и так скрыт, новые строки не нужны.
	tag, err := c.Exec(ctx, `-- name: HideProducts
		UPDATE product_overrides o SET is_visible = false, updated_at = now()
		FROM products p
		WHERE p.id = o.product_id AND p.workspace_id = $1 AND o.is_visible
		  AND ($2::uuid[] IS NULL OR p.id = ANY ($2))`, workspaceID, filter)
	return int(tag.RowsAffected()), err
}
