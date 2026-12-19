// Package media — загруженные продавцом картинки (media_assets с origin = 'upload').
package media

import (
	"context"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.k.larek.tech/larek-tech/platform/go/db"
)

type Repo struct{ db *db.DB }

func New(d *db.DB) *Repo { return &Repo{db: d} }

type Upload struct {
	WorkspaceID uuid.UUID
	File        string // <sha256>.<ext>
	Key         string // ключ в хранилище
	Mime        string
	Bytes       int
}

// Save записывает загрузку; та же картинка в пространстве уже есть — ничего не меняет.
func (r *Repo) Save(ctx context.Context, u Upload) error {
	sha, err := hex.DecodeString(strings.SplitN(u.File, ".", 2)[0])
	if err != nil {
		return err
	}
	_, err = r.db.Conn(ctx).Exec(ctx, `-- name: SaveUpload
		INSERT INTO media_assets (id, workspace_id, origin, sha256, s3_key, mime, bytes, mirror_status)
		VALUES ($1, $2, 'upload', $3, $4, $5, $6, 'done')
		ON CONFLICT (workspace_id, sha256) DO NOTHING`, uuid.Must(uuid.NewV7()), u.WorkspaceID, sha, u.Key, u.Mime, u.Bytes)
	return err
}

// Key — ключ хранилища картинки пространства; false — нет такой.
func (r *Repo) Key(ctx context.Context, workspaceID uuid.UUID, file string) (string, bool, error) {
	return r.key(ctx, `-- name: UploadKey
		SELECT s3_key FROM media_assets WHERE workspace_id = $1 AND sha256 = $2 AND s3_key IS NOT NULL`, file, workspaceID)
}

// PublicKey — ключ картинки опубликованной витрины по адресу; черновик и снятая — false.
func (r *Repo) PublicKey(ctx context.Context, slug, file string) (string, bool, error) {
	return r.key(ctx, `-- name: PublicUploadKey
		SELECT a.s3_key FROM media_assets a JOIN sites s ON s.workspace_id = a.workspace_id
		WHERE s.slug = $1 AND s.status = 'published' AND a.sha256 = $2 AND a.s3_key IS NOT NULL`, file, slug)
}

func (r *Repo) key(ctx context.Context, sql, file string, owner any) (string, bool, error) {
	sha, err := hex.DecodeString(strings.SplitN(file, ".", 2)[0])
	if err != nil {
		return "", false, nil
	}
	var key string
	err = r.db.Conn(ctx).QueryRow(ctx, sql, owner, sha).Scan(&key)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return key, err == nil, err
}
