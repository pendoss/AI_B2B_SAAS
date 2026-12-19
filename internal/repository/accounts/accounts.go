// Package accounts — пространства продавцов, подключения маркетплейса, витрины и сессии.
package accounts

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.k.larek.tech/larek-tech/platform/go/db"
)

type Repo struct{ db *db.DB }

func New(d *db.DB) *Repo { return &Repo{db: d} }

type Connection struct {
	ID          uuid.UUID
	WorkspaceID uuid.UUID
	Status      string
}

// FindConnection ищет подключение по продавцу WB; ok=false — такого магазина ещё нет.
func (r *Repo) FindConnection(ctx context.Context, sandbox bool, sellerID string) (Connection, bool, error) {
	var c Connection
	err := r.db.Conn(ctx).QueryRow(ctx, `-- name: FindConnection
		SELECT id, workspace_id, status FROM marketplace_connections
		WHERE marketplace = 'wb' AND is_sandbox = $1 AND external_seller_id = $2`,
		sandbox, sellerID).Scan(&c.ID, &c.WorkspaceID, &c.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return Connection{}, false, nil
	}
	return c, err == nil, err
}

type NewWorkspace struct {
	WorkspaceID  uuid.UUID
	ConnectionID uuid.UUID
	SiteID       uuid.UUID
	Name         string
	Sandbox      bool
	SellerID     string
	Slug         string
	Pages        []NewPage
}

type NewPage struct {
	ID     uuid.UUID
	Kind   string
	Path   string
	Title  string
	Blocks []byte
}

var ErrSlugTaken = errors.New("accounts: slug taken")

// CreateWorkspace создаёт пространство, подключение и черновик витрины со страницами.
// Вызывать внутри db.Do.
func (r *Repo) CreateWorkspace(ctx context.Context, w NewWorkspace) error {
	c := r.db.Conn(ctx)
	if _, err := c.Exec(ctx, `-- name: InsertWorkspace
		INSERT INTO workspaces (id, name) VALUES ($1, $2)`, w.WorkspaceID, w.Name); err != nil {
		return err
	}
	if _, err := c.Exec(ctx, `-- name: InsertConnection
		INSERT INTO marketplace_connections (id, workspace_id, marketplace, is_sandbox, external_seller_id)
		VALUES ($1, $2, 'wb', $3, $4)`, w.ConnectionID, w.WorkspaceID, w.Sandbox, w.SellerID); err != nil {
		return err
	}
	if _, err := c.Exec(ctx, `-- name: InsertSite
		INSERT INTO sites (id, workspace_id, slug, title) VALUES ($1, $2, $3, $4)`,
		w.SiteID, w.WorkspaceID, w.Slug, w.Name); err != nil {
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == "23505" && pe.ConstraintName == "sites_slug_key" {
			return ErrSlugTaken
		}
		return err
	}
	for _, p := range w.Pages {
		if _, err := c.Exec(ctx, `-- name: InsertPage
			INSERT INTO pages (id, site_id, kind, path, title, blocks) VALUES ($1, $2, $3, $4, $5, $6)`,
			p.ID, w.SiteID, p.Kind, p.Path, p.Title, p.Blocks); err != nil {
			return err
		}
	}
	return nil
}

// SlugTaken — занят ли slug другой витриной.
func (r *Repo) SlugTaken(ctx context.Context, slug string) (bool, error) {
	var taken bool
	err := r.db.Conn(ctx).QueryRow(ctx, `-- name: SlugTaken
		SELECT EXISTS (SELECT 1 FROM sites WHERE slug = $1)`, slug).Scan(&taken)
	return taken, err
}

// MarkConnectionActive — токен заменён рабочим.
func (r *Repo) MarkConnectionActive(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Conn(ctx).Exec(ctx, `-- name: MarkConnectionActive
		UPDATE marketplace_connections SET status = 'active' WHERE id = $1`, id)
	return err
}

type Overview struct {
	WorkspaceID  uuid.UUID
	ConnectionID uuid.UUID
	Name         string
	SiteSlug     string
	SiteStatus   string
}

// Overview — данные для GET /v1/me.
func (r *Repo) Overview(ctx context.Context, workspaceID uuid.UUID) (Overview, error) {
	o := Overview{WorkspaceID: workspaceID}
	err := r.db.Conn(ctx).QueryRow(ctx, `-- name: WorkspaceOverview
		SELECT w.name, c.id, s.slug, s.status
		FROM workspaces w
		JOIN marketplace_connections c ON c.workspace_id = w.id AND c.marketplace = 'wb'
		JOIN sites s ON s.workspace_id = w.id
		WHERE w.id = $1
		ORDER BY s.created_at
		LIMIT 1`, workspaceID).Scan(&o.Name, &o.ConnectionID, &o.SiteSlug, &o.SiteStatus)
	return o, err
}

// CreateSession сохраняет хеш токена сессии. max_expires_at новому коду не нужен (сессии не
// продлеваются), но пишется: прежняя версия сервиса при выкладке или откате не продлит сессию.
func (r *Repo) CreateSession(ctx context.Context, id, workspaceID uuid.UUID, tokenHash []byte, userAgent string, expires time.Time) error {
	_, err := r.db.Conn(ctx).Exec(ctx, `-- name: CreateSession
		INSERT INTO sessions (id, workspace_id, token_hash, user_agent, expires_at, max_expires_at)
		VALUES ($1, $2, $3, $4, $5, $5)`,
		id, workspaceID, tokenHash, userAgent, expires)
	return err
}

// ResolveSession возвращает пространство и конец живой сессии. Срок считается и от входа (ttl):
// у сессий, открытых до суточного предела, expires_at может быть на месяц вперёд.
func (r *Repo) ResolveSession(ctx context.Context, tokenHash []byte, ttl time.Duration) (id uuid.UUID, expires time.Time, ok bool, err error) {
	err = r.db.Conn(ctx).QueryRow(ctx, `-- name: ResolveSession
		SELECT workspace_id, until
		FROM sessions, LEAST(expires_at, created_at + $2::bigint * interval '1 second') AS until
		WHERE token_hash = $1 AND until > now()`,
		tokenHash, int64(ttl.Seconds())).Scan(&id, &expires)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, time.Time{}, false, nil
	}
	return id, expires, err == nil, err
}

func (r *Repo) DeleteSession(ctx context.Context, tokenHash []byte) error {
	_, err := r.db.Conn(ctx).Exec(ctx, `-- name: DeleteSession
		DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	return err
}
