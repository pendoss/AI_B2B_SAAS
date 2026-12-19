// Package publishing — опубликованные версии витрины (site_versions, site_version_products)
// и чтение черновика для публикации. Версии пишет только публикация; UPDATE версии
// запрещён триггером — откат переключает sites.published_version_id, а не меняет версию.
package publishing

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.k.larek.tech/larek-tech/platform/go/db"
)

type Repo struct{ db *db.DB }

func New(d *db.DB) *Repo { return &Repo{db: d} }

type Site struct {
	ID    uuid.UUID
	Slug  string
	Title string
	Theme json.RawMessage
}

type Page struct {
	ID        uuid.UUID
	Kind      string
	Title     string
	Blocks    json.RawMessage
	UpdatedAt time.Time
}

// Product — видимый активный товар с правками продавца.
type Product struct {
	NmID            int64
	Title           string
	Brand           string
	VendorCode      string
	Subject         string
	Description     string
	Characteristics json.RawMessage
	Photos          []string // видимые, в порядке продавца
	AddedAt         time.Time
	Rating          float64  // средняя оценка по всем отзывам WB; 0 — отзывов нет
	ReviewCount     int      // сколько всего отзывов WB
	Reviews         []Review // не скрытые продавцом: закреплённые первыми, затем новые
}

// Review — отзыв, который увидят на витрине: продавец его не скрыл (review_moderation).
type Review struct {
	Rating    int
	Text      string
	Pros      string
	Cons      string
	Author    string
	Answer    string
	CreatedAt time.Time
}

type Draft struct {
	Site     Site
	Pages    []Page
	Products []Product // в порядке продавца
}

// Draft — сохранённый черновик витрины пространства и видимые товары. Внутри db.Do строка
// витрины блокируется (FOR UPDATE): публикации одной витрины идут по очереди.
func (r *Repo) Draft(ctx context.Context, workspaceID uuid.UUID) (Draft, error) {
	c := r.db.Conn(ctx)
	var d Draft
	if err := c.QueryRow(ctx, `-- name: DraftSite
		SELECT id, slug, title, theme FROM sites WHERE workspace_id = $1 ORDER BY created_at LIMIT 1 FOR UPDATE`,
		workspaceID).Scan(&d.Site.ID, &d.Site.Slug, &d.Site.Title, &d.Site.Theme); err != nil {
		return Draft{}, err
	}
	rows, err := c.Query(ctx, `-- name: DraftPages
		SELECT id, kind, title, blocks, updated_at FROM pages WHERE site_id = $1 AND kind IN ('catalog', 'product')`, d.Site.ID)
	if err != nil {
		return Draft{}, err
	}
	if d.Pages, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (Page, error) {
		var p Page
		return p, row.Scan(&p.ID, &p.Kind, &p.Title, &p.Blocks, &p.UpdatedAt)
	}); err != nil {
		return Draft{}, err
	}
	rows, err = c.Query(ctx, `-- name: DraftProducts
		SELECT p.external_id, COALESCE(o.title, p.title), COALESCE(p.brand, ''), COALESCE(p.vendor_code, ''), COALESCE(p.subject, ''),
		       CASE WHEN o.description_source = 'custom' THEN COALESCE(o.description, '') ELSE COALESCE(p.description, '') END,
		       p.characteristics,
		       ARRAY(SELECT a.source_url FROM product_media pm
		             JOIN media_assets a ON a.id = pm.asset_id
		             LEFT JOIN product_media_layout l ON l.product_id = pm.product_id AND l.asset_id = pm.asset_id
		             WHERE pm.product_id = p.id AND pm.removed_at IS NULL AND COALESCE(l.is_visible, true)
		               AND a.source_url IS NOT NULL
		             ORDER BY COALESCE(l.position, pm.source_position), pm.source_position),
		       p.created_at,
		       COALESCE(v.rating, 0), COALESCE(v.total, 0)
		FROM products p
		JOIN product_overrides o ON o.product_id = p.id AND o.is_visible
		LEFT JOIN (
			SELECT f.product_id, round(avg(r.rating), 1) AS rating, count(*) AS total
			FROM product_siblings f JOIN reviews r ON r.product_id = f.sibling_id
			WHERE f.workspace_id = $1 GROUP BY f.product_id
		) v ON v.product_id = p.id
		WHERE p.workspace_id = $1 AND p.status = 'active'
		ORDER BY o.position NULLS LAST, p.external_id DESC`, workspaceID)
	if err != nil {
		return Draft{}, err
	}
	d.Products, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (Product, error) {
		var p Product
		return p, row.Scan(&p.NmID, &p.Title, &p.Brand, &p.VendorCode, &p.Subject, &p.Description, &p.Characteristics, &p.Photos, &p.AddedAt, &p.Rating, &p.ReviewCount)
	})
	if err != nil {
		return Draft{}, err
	}
	return d, r.visibleReviews(ctx, workspaceID, d.Products)
}

// visibleReviews раскладывает по товарам отзывы, свои и других вариантов склейки: закреплённые первыми, затем по позиции продавца,
// затем новые. Скрытых нет; товары, у которых продавец выключил отзывы, — без них. На каждую
// оценку — не больше 20: столько показывает блок при любом minRating, а отзывов бывают тысячи.
func (r *Repo) visibleReviews(ctx context.Context, workspaceID uuid.UUID, products []Product) error {
	byNm := make(map[int64]*Product, len(products))
	for i := range products {
		byNm[products[i].NmID] = &products[i]
	}
	rows, err := r.db.Conn(ctx).Query(ctx, `-- name: DraftVisibleReviews
		SELECT external_id, rating, text, pros, cons, author, answer, created_at_source
		FROM (
			SELECT p.external_id, r.rating, COALESCE(r.text, '') AS text, COALESCE(r.pros, '') AS pros, COALESCE(r.cons, '') AS cons,
			       COALESCE(r.author_name, '') AS author, COALESCE(r.answer_text, '') AS answer, r.created_at_source,
			       row_number() OVER w AS place, row_number() OVER (PARTITION BY p.id, r.rating ORDER BY
			         COALESCE(m.is_pinned, false) DESC, m.position NULLS LAST, r.created_at_source DESC, r.id) AS place_in_rating
			FROM product_siblings f
			JOIN reviews r ON r.product_id = f.sibling_id
			JOIN products p ON p.id = f.product_id
			JOIN product_overrides o ON o.product_id = p.id AND o.is_visible AND o.reviews_visible
			LEFT JOIN review_moderation m ON m.review_id = r.id
			WHERE f.workspace_id = $1 AND m.status IS DISTINCT FROM 'hidden'
			WINDOW w AS (PARTITION BY p.id ORDER BY
			  COALESCE(m.is_pinned, false) DESC, m.position NULLS LAST, r.created_at_source DESC, r.id)
		) v
		WHERE place_in_rating <= 20
		ORDER BY external_id, place`, workspaceID)
	if err != nil {
		return err
	}
	var nm int64
	var rv Review
	_, err = pgx.ForEachRow(rows, []any{&nm, &rv.Rating, &rv.Text, &rv.Pros, &rv.Cons, &rv.Author, &rv.Answer, &rv.CreatedAt}, func() error {
		if p := byNm[nm]; p != nil { // отзывы скрытых товаров не нужны
			p.Reviews = append(p.Reviews, rv)
		}
		return nil
	})
	return err
}

// InsertVersion — новая версия витрины с номером max + 1 и документы её товаров. Вызывать
// внутри db.Do после Draft: блокировка витрины не даёт двум версиям получить один номер.
func (r *Repo) InsertVersion(ctx context.Context, id, siteID uuid.UUID, manifest []byte, docs map[int64][]byte) (int, error) {
	c := r.db.Conn(ctx)
	var number int
	if err := c.QueryRow(ctx, `-- name: InsertSiteVersion
		INSERT INTO site_versions (id, site_id, number, manifest)
		SELECT $1, $2, COALESCE(MAX(number), 0) + 1, $3 FROM site_versions WHERE site_id = $2
		RETURNING number`, id, siteID, manifest).Scan(&number); err != nil {
		return 0, err
	}
	nmIDs, bodies := make([]int64, 0, len(docs)), make([]string, 0, len(docs))
	for nm, doc := range docs {
		nmIDs, bodies = append(nmIDs, nm), append(bodies, string(doc))
	}
	_, err := c.Exec(ctx, `-- name: InsertSiteVersionProducts
		INSERT INTO site_version_products (version_id, nm_id, doc)
		SELECT $1, nm, doc::jsonb FROM unnest($2::bigint[], $3::text[]) AS t (nm, doc)`, id, nmIDs, bodies)
	return number, err
}

// Show — витрина показывает версию: и после публикации, и при откате.
func (r *Repo) Show(ctx context.Context, siteID, versionID uuid.UUID) error {
	_, err := r.db.Conn(ctx).Exec(ctx, `-- name: ShowSiteVersion
		UPDATE sites SET published_version_id = $2, status = 'published', updated_at = now() WHERE id = $1`,
		siteID, versionID)
	return err
}

type Version struct {
	ID            uuid.UUID
	Number        int
	CreatedAt     time.Time
	ProductsCount int
	Current       bool            // её показывает опубликованная витрина
	Manifest      json.RawMessage // только у Version
}

const versionColumns = `v.id, v.number, v.created_at,
	(SELECT count(*) FROM site_version_products vp WHERE vp.version_id = v.id),
	s.status = 'published' AND s.published_version_id = v.id`

// Versions — версии витрины пространства, новые первыми.
func (r *Repo) Versions(ctx context.Context, workspaceID uuid.UUID) ([]Version, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `-- name: ListSiteVersions
		SELECT `+versionColumns+` FROM site_versions v JOIN sites s ON s.id = v.site_id
		WHERE s.workspace_id = $1 ORDER BY v.number DESC`, workspaceID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Version, error) {
		var v Version
		return v, row.Scan(&v.ID, &v.Number, &v.CreatedAt, &v.ProductsCount, &v.Current)
	})
}

// Version — версия с манифестом; false — нет такой у витрины пространства.
func (r *Repo) Version(ctx context.Context, workspaceID uuid.UUID, number int) (Version, bool, error) {
	var v Version
	err := r.db.Conn(ctx).QueryRow(ctx, `-- name: GetSiteVersion
		SELECT `+versionColumns+`, v.manifest FROM site_versions v JOIN sites s ON s.id = v.site_id
		WHERE s.workspace_id = $1 AND v.number = $2`, workspaceID, number).
		Scan(&v.ID, &v.Number, &v.CreatedAt, &v.ProductsCount, &v.Current, &v.Manifest)
	if errors.Is(err, pgx.ErrNoRows) {
		return Version{}, false, nil
	}
	return v, err == nil, err
}

// Restore — откат: витрина показывает версию number, новая версия не создаётся.
// false — такой версии у витрины пространства нет.
func (r *Repo) Restore(ctx context.Context, workspaceID uuid.UUID, number int) (bool, error) {
	tag, err := r.db.Conn(ctx).Exec(ctx, `-- name: RestoreSiteVersion
		UPDATE sites s SET published_version_id = v.id, status = 'published', updated_at = now()
		FROM site_versions v WHERE v.site_id = s.id AND s.workspace_id = $1 AND v.number = $2`, workspaceID, number)
	return tag.RowsAffected() > 0, err
}

// Unpublish снимает витрину с публикации; версия и published_version_id сохраняются.
// false — витрина и так не опубликована.
func (r *Repo) Unpublish(ctx context.Context, workspaceID uuid.UUID) (bool, error) {
	tag, err := r.db.Conn(ctx).Exec(ctx, `-- name: UnpublishSite
		UPDATE sites SET status = 'unpublished', updated_at = now() WHERE workspace_id = $1 AND status = 'published'`,
		workspaceID)
	return tag.RowsAffected() > 0, err
}

// Published — опубликованная версия витрины по адресу: id версии (для ETag) и манифест.
// false — витрины нет, она черновик или снята.
func (r *Repo) Published(ctx context.Context, slug string) (uuid.UUID, []byte, bool, error) {
	return r.public(ctx, `-- name: PublishedManifest
		SELECT v.id, v.manifest FROM sites s JOIN site_versions v ON v.id = s.published_version_id
		WHERE s.slug = $1 AND s.status = 'published'`, slug)
}

// PublishedProduct — документ страницы товара из опубликованной версии.
func (r *Repo) PublishedProduct(ctx context.Context, slug string, nmID int64) (uuid.UUID, []byte, bool, error) {
	return r.public(ctx, `-- name: PublishedProduct
		SELECT v.id, vp.doc FROM sites s
		JOIN site_versions v ON v.id = s.published_version_id
		JOIN site_version_products vp ON vp.version_id = v.id AND vp.nm_id = $2
		WHERE s.slug = $1 AND s.status = 'published'`, slug, nmID)
}

func (r *Repo) public(ctx context.Context, sql string, args ...any) (uuid.UUID, []byte, bool, error) {
	var (
		id  uuid.UUID
		doc []byte
	)
	err := r.db.Conn(ctx).QueryRow(ctx, sql, args...).Scan(&id, &doc)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, nil, false, nil
	}
	return id, doc, err == nil, err
}
