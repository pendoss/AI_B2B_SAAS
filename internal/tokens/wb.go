// Package tokens хранит токены WB продавцов в [vault] платформы: шифрует
// transit-ключ OpenBao, шифротексты лежат в нашей БД (таблицы larek_vault_*).
// Subject — workspace:<uuid>; в Info только открытые поля для экрана статуса.
package tokens

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/db"
	"git.k.larek.tech/larek-tech/platform/go/vault"
)

type Subject string

func SubjectFor(workspaceID uuid.UUID) Subject { return Subject("workspace:" + workspaceID.String()) }

// WBTokenInfo — открытая часть записи. Новые поля — только с дефолтом (без vault:"required").
type WBTokenInfo struct {
	SellerID  string `vault:"required"`
	Last4     string
	Scopes    []string
	ReadOnly  bool
	Sandbox   bool
	ExpiresAt time.Time
}

type WBToken struct {
	vault.Sealed
	Token string
}

var WB = vault.NewSpace[Subject, WBTokenInfo, WBToken]("api/wb",
	vault.Fingerprint(func(t WBToken) string { return t.Token }))

var ErrNotFound = errors.New("tokens: not found")

// Init подключает vault к БД сервиса; вызывать один раз на старте.
func Init(ctx context.Context, pdb *db.DB) (close func(), err error) {
	v, err := vault.Init(ctx, vault.Config{DB: pdb})
	if err != nil {
		return nil, err
	}
	return v.Close, nil
}

type Store struct{}

func (Store) Put(ctx context.Context, workspaceID uuid.UUID, info WBTokenInfo, raw string) error {
	_, err := WB.Put(ctx, SubjectFor(workspaceID), info, WBToken{Token: raw})
	return err
}

// Info — статус токена без расшифровки.
func (Store) Info(ctx context.Context, workspaceID uuid.UUID) (WBTokenInfo, error) {
	e, err := WB.Info(ctx, SubjectFor(workspaceID))
	if errors.Is(err, vault.ErrNotFound) {
		return WBTokenInfo{}, ErrNotFound
	}
	if err != nil {
		return WBTokenInfo{}, err
	}
	return e.Info, nil
}

// Open расшифровывает токен (пишется в аудит vault) — только для вызовов WB.
func (Store) Open(ctx context.Context, workspaceID uuid.UUID) (string, error) {
	o, err := WB.Open(ctx, SubjectFor(workspaceID))
	if errors.Is(err, vault.ErrNotFound) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return o.Sealed.Token, nil
}
