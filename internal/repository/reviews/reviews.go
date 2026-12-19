// Package reviews — отзывы товара для кабинета и их модерация (review_moderation).
// Текст отзыва не меняется никогда (БП-5): кабинет пишет только модерацию.
// Нет строки модерации — отзыв pending: продавец его не трогал, на витрине он виден. Не виден только hidden.
package reviews

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.k.larek.tech/larek-tech/platform/go/db"
)

type Repo struct{ db *db.DB }

func New(d *db.DB) *Repo { return &Repo{db: d} }

type Review struct {
	ID        uuid.UUID
	Rating    int
	Text      string
	Pros      string
	Cons      string
	Author    string
	Answer    string
	CreatedAt time.Time
	Status    string // pending, shown, hidden
	Pinned    bool
}

// columns — поля Review по порядку scan; m — модерация, r — отзыв.
const columns = `r.id, r.rating, COALESCE(r.text, ''), COALESCE(r.pros, ''), COALESCE(r.cons, ''),
	COALESCE(r.author_name, ''), COALESCE(r.answer_text, ''), r.created_at_source,
	COALESCE(m.status, 'pending'), COALESCE(m.is_pinned, false)`

func scan(row pgx.Row) (Review, error) {
	var rv Review
	err := row.Scan(&rv.ID, &rv.Rating, &rv.Text, &rv.Pros, &rv.Cons, &rv.Author, &rv.Answer, &rv.CreatedAt, &rv.Status, &rv.Pinned)
	return rv, err
}

// Page — страница отзывов товара и счётчики по всем его отзывам.
type Page struct {
	Items []Review
	Total int
	Shown int // не скрытые
}

// List — отзывы товара пространства и других вариантов его склейки: закреплённые первыми, затем новые.
// found = false — товара нет или он чужой.
func (r *Repo) List(ctx context.Context, workspaceID, productID uuid.UUID, offset, limit int) (p Page, found bool, err error) {
	c := r.db.Conn(ctx)
	err = c.QueryRow(ctx, `-- name: CountProductReviews
		SELECT EXISTS (SELECT 1 FROM products WHERE workspace_id = $1 AND id = $2),
		       count(r.id), count(r.id) FILTER (WHERE m.status IS DISTINCT FROM 'hidden')
		FROM product_siblings f JOIN reviews r ON r.product_id = f.sibling_id
		LEFT JOIN review_moderation m ON m.review_id = r.id
		WHERE f.workspace_id = $1 AND f.product_id = $2`, workspaceID, productID).Scan(&found, &p.Total, &p.Shown)
	if err != nil || !found {
		return Page{}, found, err
	}
	rows, err := c.Query(ctx, `-- name: ListProductReviews
		SELECT `+columns+`
		FROM product_siblings f JOIN reviews r ON r.product_id = f.sibling_id
		LEFT JOIN review_moderation m ON m.review_id = r.id
		WHERE f.workspace_id = $1 AND f.product_id = $2
		ORDER BY COALESCE(m.is_pinned, false) DESC, r.created_at_source DESC, r.id
		OFFSET $3 LIMIT $4`, workspaceID, productID, offset, limit)
	if err != nil {
		return Page{}, false, err
	}
	p.Items, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (Review, error) { return scan(row) })
	return p, true, err
}

// Moderate задаёт статус отзыва пространства (shown или hidden) и закрепление;
// закрепить можно только показанный. found = false — отзыва нет или он чужой.
func (r *Repo) Moderate(ctx context.Context, workspaceID, reviewID uuid.UUID, status string, pinned bool) (Review, bool, error) {
	rv, err := scan(r.db.Conn(ctx).QueryRow(ctx, `-- name: ModerateReview
		WITH m AS (
			INSERT INTO review_moderation (review_id, status, is_pinned)
			SELECT id, $3, $4 AND $3 = 'shown' FROM reviews WHERE workspace_id = $1 AND id = $2
			ON CONFLICT (review_id) DO UPDATE SET
				status = EXCLUDED.status, is_pinned = EXCLUDED.is_pinned, moderated_at = now()
			RETURNING review_id, status, is_pinned
		)
		SELECT `+columns+` FROM m JOIN reviews r ON r.id = m.review_id`, workspaceID, reviewID, status, pinned))
	if errors.Is(err, pgx.ErrNoRows) {
		return Review{}, false, nil
	}
	return rv, err == nil, err
}
