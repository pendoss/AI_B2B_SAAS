// Package sites — витрина продавца и черновики её страниц (конфиг блоков wbsite.page/1).
package sites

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
	ID     uuid.UUID
	Slug   string
	Title  string
	Status string
	Theme  json.RawMessage
	Pages  []Page
}

type Page struct {
	ID        uuid.UUID
	Kind      string
	Path      string
	Title     string
	Blocks    json.RawMessage
	UpdatedAt time.Time
}

// Get — витрина пространства (в MVP одна) со страницами: сначала каталог, потом товар, потом свои.
func (r *Repo) Get(ctx context.Context, workspaceID uuid.UUID) (Site, error) {
	c := r.db.Conn(ctx)
	var s Site
	if err := c.QueryRow(ctx, `-- name: GetSite
		SELECT id, slug, title, status, theme FROM sites WHERE workspace_id = $1 ORDER BY created_at LIMIT 1`, workspaceID).
		Scan(&s.ID, &s.Slug, &s.Title, &s.Status, &s.Theme); err != nil {
		return Site{}, err
	}
	rows, err := c.Query(ctx, `-- name: ListPages
		SELECT id, kind, path, title, blocks, updated_at FROM pages WHERE site_id = $1
		ORDER BY CASE kind WHEN 'catalog' THEN 0 WHEN 'product' THEN 1 ELSE 2 END, path`, s.ID)
	if err != nil {
		return Site{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var p Page
		if err := rows.Scan(&p.ID, &p.Kind, &p.Path, &p.Title, &p.Blocks, &p.UpdatedAt); err != nil {
			return Site{}, err
		}
		s.Pages = append(s.Pages, p)
	}
	return s, rows.Err()
}

// PageKind — вид страницы пространства; false — нет такой или она чужая.
func (r *Repo) PageKind(ctx context.Context, workspaceID, pageID uuid.UUID) (string, bool, error) {
	var kind string
	err := r.db.Conn(ctx).QueryRow(ctx, `-- name: GetPageKind
		SELECT p.kind FROM pages p JOIN sites s ON s.id = p.site_id
		WHERE p.id = $2 AND s.workspace_id = $1`, workspaceID, pageID).Scan(&kind)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return kind, err == nil, err
}

// SetTheme заменяет оформление витрины пространства (sites.theme).
func (r *Repo) SetTheme(ctx context.Context, workspaceID uuid.UUID, theme []byte) error {
	_, err := r.db.Conn(ctx).Exec(ctx, `-- name: SetSiteTheme
		UPDATE sites SET theme = $2, updated_at = now() WHERE workspace_id = $1`, workspaceID, theme)
	return err
}

// SaveBlocks пишет конфиг блоков страницы. Опубликованные версии не меняются (они в site_versions).
func (r *Repo) SaveBlocks(ctx context.Context, workspaceID, pageID uuid.UUID, blocks []byte) (Page, bool, error) {
	var p Page
	err := r.db.Conn(ctx).QueryRow(ctx, `-- name: SavePageBlocks
		UPDATE pages p SET blocks = $3, updated_at = now()
		FROM sites s
		WHERE p.id = $2 AND p.site_id = s.id AND s.workspace_id = $1
		RETURNING p.id, p.kind, p.path, p.title, p.blocks, p.updated_at`, workspaceID, pageID, blocks).
		Scan(&p.ID, &p.Kind, &p.Path, &p.Title, &p.Blocks, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Page{}, false, nil
	}
	return p, err == nil, err
}

// MissingNmIDs — nmID из списка, которых нет среди товаров пространства.
func (r *Repo) MissingNmIDs(ctx context.Context, workspaceID uuid.UUID, nmIDs []int64) ([]int64, error) {
	if len(nmIDs) == 0 {
		return nil, nil
	}
	rows, err := r.db.Conn(ctx).Query(ctx, `-- name: MissingNmIDs
		SELECT u.nm FROM unnest($2::bigint[]) AS u(nm)
		WHERE NOT EXISTS (SELECT 1 FROM products p WHERE p.workspace_id = $1 AND p.external_id = u.nm)`,
		workspaceID, nmIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// MissingMedia — картинки из списка (<sha256>.<ext>), которых нет среди загрузок пространства.
func (r *Repo) MissingMedia(ctx context.Context, workspaceID uuid.UUID, files []string) ([]string, error) {
	if len(files) == 0 {
		return nil, nil
	}
	rows, err := r.db.Conn(ctx).Query(ctx, `-- name: MissingMedia
		SELECT f FROM unnest($2::text[]) AS u(f)
		WHERE NOT EXISTS (SELECT 1 FROM media_assets a WHERE a.workspace_id = $1 AND a.origin = 'upload'
		                  AND encode(a.sha256, 'hex') = split_part(u.f, '.', 1))`, workspaceID, files)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
