// Package catalog — данные маркетплейса (товары, фото) и отчёты импорта.
// Правки продавца (product_overrides, product_media_layout) здесь только читаются:
// импорт в них не пишет никогда (БП-4).
package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.k.larek.tech/larek-tech/platform/go/db"
)

type Repo struct{ db *db.DB }

func New(d *db.DB) *Repo { return &Repo{db: d} }

type Product struct {
	ID              uuid.UUID
	WorkspaceID     uuid.UUID
	ConnectionID    uuid.UUID
	ExternalID      int64
	GroupID         int64
	VendorCode      string
	Title           string
	Brand           string
	Subject         string
	Description     string
	Characteristics json.RawMessage
	SourceUpdatedAt time.Time
	SourceHash      []byte
	PhotoURLs       []string // в порядке WB
}

type UpsertResult int

const (
	Unchanged UpsertResult = iota
	Added
	Updated
)

// UpsertProduct пишет карточку и её фото. Карточка с тем же source_hash не трогается.
// Вызывать внутри db.Do. newID — id для новой строки товара, newAssetID — генератор id фото.
func (r *Repo) UpsertProduct(ctx context.Context, p Product, newAssetID func() uuid.UUID) (uuid.UUID, UpsertResult, error) {
	c := r.db.Conn(ctx)
	var (
		id       uuid.UUID
		inserted bool
	)
	err := c.QueryRow(ctx, `-- name: UpsertProduct
		INSERT INTO products (id, workspace_id, connection_id, external_id, group_id, vendor_code, title, brand,
		                      subject, description, characteristics, source_updated_at, source_hash, status)
		VALUES ($1, $2, $3, $4, NULLIF($5::bigint, 0), $6, $7, $8, $9, $10, $11, $12, $13, 'active')
		ON CONFLICT (connection_id, external_id) DO UPDATE SET
			group_id = EXCLUDED.group_id, vendor_code = EXCLUDED.vendor_code, title = EXCLUDED.title,
			brand = EXCLUDED.brand, subject = EXCLUDED.subject, description = EXCLUDED.description,
			characteristics = EXCLUDED.characteristics, source_updated_at = EXCLUDED.source_updated_at,
			source_hash = EXCLUDED.source_hash, status = 'active', updated_at = now()
		WHERE products.source_hash IS DISTINCT FROM EXCLUDED.source_hash OR products.status <> 'active'
		RETURNING id, (xmax = 0)`,
		p.ID, p.WorkspaceID, p.ConnectionID, p.ExternalID, p.GroupID, p.VendorCode, p.Title, p.Brand,
		p.Subject, p.Description, p.Characteristics, nullTime(p.SourceUpdatedAt), p.SourceHash,
	).Scan(&id, &inserted)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, Unchanged, nil // хеш тот же — карточка не менялась
	}
	if err != nil {
		return uuid.Nil, Unchanged, err
	}
	if err := r.syncPhotos(ctx, id, p.WorkspaceID, p.PhotoURLs, newAssetID); err != nil {
		return uuid.Nil, Unchanged, err
	}
	if inserted {
		return id, Added, nil
	}
	return id, Updated, nil
}

// syncPhotos: фото WB — media_assets по source_url (без скачивания), порядок — в product_media;
// пропавшее с WB фото помечается removed_at, а не удаляется.
func (r *Repo) syncPhotos(ctx context.Context, productID, workspaceID uuid.UUID, urls []string, newAssetID func() uuid.UUID) error {
	c := r.db.Conn(ctx)
	assetIDs := make([]uuid.UUID, 0, len(urls))
	for _, u := range urls {
		var id uuid.UUID
		err := c.QueryRow(ctx, `-- name: UpsertWBAsset
			INSERT INTO media_assets (id, workspace_id, origin, kind, source_url)
			VALUES ($1, $2, 'wb', 'photo', $3)
			ON CONFLICT (workspace_id, source_url) DO UPDATE SET source_url = EXCLUDED.source_url
			RETURNING id`, newAssetID(), workspaceID, u).Scan(&id)
		if err != nil {
			return err
		}
		assetIDs = append(assetIDs, id)
	}
	for pos, aid := range assetIDs {
		if _, err := c.Exec(ctx, `-- name: UpsertProductMedia
			INSERT INTO product_media (product_id, asset_id, workspace_id, source_position)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (product_id, asset_id) DO UPDATE SET source_position = EXCLUDED.source_position, removed_at = NULL`,
			productID, aid, workspaceID, pos); err != nil {
			return err
		}
	}
	_, err := c.Exec(ctx, `-- name: MarkRemovedMedia
		UPDATE product_media SET removed_at = now()
		WHERE product_id = $1 AND removed_at IS NULL AND NOT (asset_id = ANY($2))`, productID, assetIDs)
	return err
}

func nullTime(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t
}

// Review — отзыв WB к товару подключения (товар — по nmID).
type Review struct {
	ID           uuid.UUID
	ConnectionID uuid.UUID
	ExternalID   string
	NmID         int64
	Rating       int
	Text         string
	Pros         string
	Cons         string
	Author       string
	Answer       string
	MatchingSize string
	CreatedAt    time.Time
}

// UpsertReview пишет отзыв; тот же отзыв без изменений не трогается. Модерацию
// (review_moderation) не трогает: её пишет только кабинет. Товара с таким nmID
// у подключения нет — отзыв пропускается (Unchanged).
func (r *Repo) UpsertReview(ctx context.Context, rv Review) (UpsertResult, error) {
	var inserted *bool
	err := r.db.Conn(ctx).QueryRow(ctx, `-- name: UpsertReview
		WITH up AS (
			INSERT INTO reviews (id, workspace_id, product_id, external_id, rating, text, pros, cons,
			                     author_name, answer_text, matching_size, created_at_source)
			SELECT $1, p.workspace_id, p.id, $4, $5, NULLIF($6, ''), NULLIF($7, ''), NULLIF($8, ''),
			       NULLIF($9, ''), NULLIF($10, ''), NULLIF($11, ''), $12
			FROM products p WHERE p.connection_id = $2 AND p.external_id = $3
			ON CONFLICT (workspace_id, external_id) DO UPDATE SET
				product_id = EXCLUDED.product_id, rating = EXCLUDED.rating, text = EXCLUDED.text,
				pros = EXCLUDED.pros, cons = EXCLUDED.cons, author_name = EXCLUDED.author_name,
				answer_text = EXCLUDED.answer_text, matching_size = EXCLUDED.matching_size,
				created_at_source = EXCLUDED.created_at_source, imported_at = now()
			WHERE (reviews.product_id, reviews.rating, reviews.text, reviews.pros, reviews.cons, reviews.author_name,
			       reviews.answer_text, reviews.matching_size, reviews.created_at_source)
			      IS DISTINCT FROM
			      (EXCLUDED.product_id, EXCLUDED.rating, EXCLUDED.text, EXCLUDED.pros, EXCLUDED.cons, EXCLUDED.author_name,
			       EXCLUDED.answer_text, EXCLUDED.matching_size, EXCLUDED.created_at_source)
			RETURNING xmax = 0 AS inserted
		)
		SELECT (SELECT inserted FROM up)`,
		rv.ID, rv.ConnectionID, rv.NmID, rv.ExternalID, rv.Rating, rv.Text, rv.Pros, rv.Cons,
		rv.Author, rv.Answer, rv.MatchingSize, rv.CreatedAt).Scan(&inserted)
	switch {
	case err != nil:
		return Unchanged, err
	case inserted == nil:
		return Unchanged, nil
	case *inserted:
		return Added, nil
	}
	return Updated, nil
}

type ListItem struct {
	ID          uuid.UUID
	NmID        int64
	Title       string
	Brand       string
	VendorCode  string
	Subject     string
	Photo       string
	PhotosCount int
	Visible     bool
	Status      string
}

// ListCursor — позиция в списке: товары упорядочены по nmID по убыванию.
type ListCursor struct{ NmID int64 }

type ListQuery struct {
	WorkspaceID uuid.UUID
	Search      string
	After       *ListCursor
	Limit       int
}

// List — товары для админки: название с учётом правки продавца, первое видимое фото.
func (r *Repo) List(ctx context.Context, q ListQuery) (items []ListItem, total int, err error) {
	c := r.db.Conn(ctx)
	var after any
	if q.After != nil {
		after = q.After.NmID
	}
	rows, err := c.Query(ctx, `-- name: ListProducts
		SELECT p.id, p.external_id, COALESCE(o.title, p.title), COALESCE(p.brand, ''), COALESCE(p.vendor_code, ''),
		       COALESCE(p.subject, ''),
		       COALESCE((SELECT a.source_url FROM product_media pm JOIN media_assets a ON a.id = pm.asset_id
		                 WHERE pm.product_id = p.id AND pm.removed_at IS NULL
		                 ORDER BY pm.source_position LIMIT 1), ''),
		       (SELECT count(*) FROM product_media pm WHERE pm.product_id = p.id AND pm.removed_at IS NULL),
		       COALESCE(o.is_visible, false), p.status
		FROM products p
		LEFT JOIN product_overrides o ON o.product_id = p.id
		WHERE p.workspace_id = $1
		  AND ($2 = '' OR p.title ILIKE '%' || $2 || '%' OR p.vendor_code ILIKE '%' || $2 || '%' OR p.external_id::text = $2)
		  AND ($3::bigint IS NULL OR p.external_id < $3)
		ORDER BY p.external_id DESC
		LIMIT $4`, q.WorkspaceID, q.Search, after, q.Limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var it ListItem
		if err := rows.Scan(&it.ID, &it.NmID, &it.Title, &it.Brand, &it.VendorCode, &it.Subject, &it.Photo,
			&it.PhotosCount, &it.Visible, &it.Status); err != nil {
			return nil, 0, err
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	err = c.QueryRow(ctx, `-- name: CountProducts
		SELECT count(*) FROM products p
		WHERE p.workspace_id = $1
		  AND ($2 = '' OR p.title ILIKE '%' || $2 || '%' OR p.vendor_code ILIKE '%' || $2 || '%' OR p.external_id::text = $2)`,
		q.WorkspaceID, q.Search).Scan(&total)
	return items, total, err
}

// Detail — товар целиком для просмотра в админке.
type Detail struct {
	ID              uuid.UUID
	NmID            int64
	GroupID         int64
	Title           string // с учётом правки продавца
	VendorCode      string
	Brand           string
	Subject         string
	Description     string // с учётом правки продавца
	Status          string
	Visible         bool
	ReviewsVisible  bool            // отзывы товара показываются на витрине
	Characteristics json.RawMessage // как пришло с WB: [{id, name, value}]
	SourceUpdatedAt *time.Time
	UpdatedAt       time.Time
	Photos          []DetailPhoto
}

// Characteristic — характеристика товара: название и значения строками.
type Characteristic struct {
	Name   string
	Values []string
}

// ParseCharacteristics приводит характеристики WB к списку «название — значения строками».
// Значение у WB — массив строк или чисел, иногда одно значение; пустые пропускаются.
func ParseCharacteristics(raw json.RawMessage) []Characteristic {
	var out []Characteristic
	var src []struct {
		Name  string          `json:"name"`
		Value json.RawMessage `json:"value"`
	}
	if len(raw) == 0 || json.Unmarshal(raw, &src) != nil {
		return out
	}
	for _, c := range src {
		name, vals := strings.TrimSpace(c.Name), values(c.Value)
		if name == "" || len(vals) == 0 {
			continue
		}
		out = append(out, Characteristic{Name: name, Values: vals})
	}
	return out
}

func values(raw json.RawMessage) []string {
	var list []any
	if len(raw) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		var one any
		if json.Unmarshal(raw, &one) != nil {
			return nil
		}
		list = []any{one}
	}
	out := make([]string, 0, len(list))
	for _, v := range list {
		switch x := v.(type) {
		case string:
			if s := strings.TrimSpace(x); s != "" {
				out = append(out, s)
			}
		case float64:
			out = append(out, strconv.FormatFloat(x, 'f', -1, 64))
		case bool:
			out = append(out, map[bool]string{true: "да", false: "нет"}[x])
		}
	}
	return out
}

type DetailPhoto struct {
	AssetID uuid.UUID
	URL     string
	Visible bool
}

// Get — товар пространства по id; false — нет такого или он чужой.
// Фото — без пропавших с WB, в порядке раскладки продавца, иначе как на WB.
func (r *Repo) Get(ctx context.Context, workspaceID, id uuid.UUID) (Detail, bool, error) {
	c := r.db.Conn(ctx)
	var d Detail
	err := c.QueryRow(ctx, `-- name: GetProduct
		SELECT p.id, p.external_id, COALESCE(p.group_id, 0), COALESCE(o.title, p.title), COALESCE(p.vendor_code, ''),
		       COALESCE(p.brand, ''), COALESCE(p.subject, ''),
		       CASE WHEN o.description_source = 'custom' THEN COALESCE(o.description, '') ELSE COALESCE(p.description, '') END,
		       p.status, COALESCE(o.is_visible, false), COALESCE(o.reviews_visible, true), p.characteristics, p.source_updated_at, p.updated_at
		FROM products p
		LEFT JOIN product_overrides o ON o.product_id = p.id
		WHERE p.workspace_id = $1 AND p.id = $2`, workspaceID, id).
		Scan(&d.ID, &d.NmID, &d.GroupID, &d.Title, &d.VendorCode, &d.Brand, &d.Subject, &d.Description,
			&d.Status, &d.Visible, &d.ReviewsVisible, &d.Characteristics, &d.SourceUpdatedAt, &d.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Detail{}, false, nil
	}
	if err != nil {
		return Detail{}, false, err
	}
	rows, err := c.Query(ctx, `-- name: GetProductPhotos
		SELECT a.id, COALESCE(a.source_url, ''), COALESCE(l.is_visible, true)
		FROM product_media pm
		JOIN media_assets a ON a.id = pm.asset_id
		LEFT JOIN product_media_layout l ON l.product_id = pm.product_id AND l.asset_id = pm.asset_id
		WHERE pm.product_id = $1 AND pm.removed_at IS NULL
		ORDER BY COALESCE(l.position, pm.source_position), pm.source_position`, d.ID)
	if err != nil {
		return Detail{}, false, err
	}
	defer rows.Close()
	for rows.Next() {
		var ph DetailPhoto
		if err := rows.Scan(&ph.AssetID, &ph.URL, &ph.Visible); err != nil {
			return Detail{}, false, err
		}
		d.Photos = append(d.Photos, ph)
	}
	return d, true, rows.Err()
}

// ArchiveMissing помечает archived товары подключения, которых не было в полном проходе импорта (БП-6).
func (r *Repo) ArchiveMissing(ctx context.Context, connectionID uuid.UUID, seen []int64) (int, error) {
	tag, err := r.db.Conn(ctx).Exec(ctx, `-- name: ArchiveMissingProducts
		UPDATE products SET status = 'archived', updated_at = now()
		WHERE connection_id = $1 AND status = 'active' AND NOT (external_id = ANY($2))`, connectionID, seen)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

// Sync runs ---------------------------------------------------------------

type SyncRun struct {
	ID         uuid.UUID
	Kind       string
	Status     string
	StartedAt  time.Time
	FinishedAt *time.Time
	Added      int
	Updated    int
	Archived   int
	Failed     int
	Cursor     json.RawMessage
	NextAt     *time.Time // прогон ждёт в очереди: когда продолжится
}

func (r *Repo) StartRun(ctx context.Context, id, connectionID uuid.UUID, kind string) error {
	_, err := r.db.Conn(ctx).Exec(ctx, `-- name: StartSyncRun
		INSERT INTO sync_runs (id, connection_id, kind, status) VALUES ($1, $2, $3, 'running')`, id, connectionID, kind)
	return err
}

// SaveProgress сохраняет счётчики и курсор после каждой страницы — продолжение после сбоя.
func (r *Repo) SaveProgress(ctx context.Context, run SyncRun) error {
	_, err := r.db.Conn(ctx).Exec(ctx, `-- name: SaveSyncProgress
		UPDATE sync_runs SET added = $2, updated = $3, archived = $4, failed = $5, cursor = $6 WHERE id = $1`,
		run.ID, run.Added, run.Updated, run.Archived, run.Failed, run.Cursor)
	return err
}

func (r *Repo) FinishRun(ctx context.Context, id uuid.UUID, status string, errMsg string) error {
	var errs any = []byte("[]")
	if errMsg != "" {
		b, _ := json.Marshal([]map[string]string{{"message": errMsg}})
		errs = b
	}
	_, err := r.db.Conn(ctx).Exec(ctx, `-- name: FinishSyncRun
		UPDATE sync_runs SET status = $2, finished_at = now(), errors = $3 WHERE id = $1`, id, status, errs)
	return err
}

// GetRun — прогон по id (для продолжения задачи после сбоя).
func (r *Repo) GetRun(ctx context.Context, id uuid.UUID) (SyncRun, bool, error) {
	var s SyncRun
	err := r.db.Conn(ctx).QueryRow(ctx, `-- name: GetSyncRun
		SELECT id, kind, status, started_at, finished_at, added, updated, archived, failed, COALESCE(cursor, 'null')
		FROM sync_runs WHERE id = $1`, id).
		Scan(&s.ID, &s.Kind, &s.Status, &s.StartedAt, &s.FinishedAt, &s.Added, &s.Updated, &s.Archived, &s.Failed, &s.Cursor)
	if errors.Is(err, pgx.ErrNoRows) {
		return SyncRun{}, false, nil
	}
	return s, err == nil, err
}

// RecentRuns — последние прогоны пространства, новые первыми.
func (r *Repo) RecentRuns(ctx context.Context, workspaceID uuid.UUID, limit int) ([]SyncRun, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `-- name: RecentSyncRuns
		SELECT s.id, s.kind, s.status, s.started_at, s.finished_at, s.added, s.updated, s.archived, s.failed, j.run_at
		FROM sync_runs s JOIN marketplace_connections c ON c.id = s.connection_id
		LEFT JOIN jobs j ON j.id = s.id AND j.status = 'queued' -- id прогона = id задачи
		WHERE c.workspace_id = $1
		ORDER BY s.started_at DESC LIMIT $2`, workspaceID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SyncRun
	for rows.Next() {
		var s SyncRun
		if err := rows.Scan(&s.ID, &s.Kind, &s.Status, &s.StartedAt, &s.FinishedAt, &s.Added, &s.Updated, &s.Archived, &s.Failed, &s.NextAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
