package syncing

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/accounts"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/tasks"
)

type fake struct {
	conn, id uuid.UUID
	err      error
	key      string
	args     any
}

func (f *fake) Overview(context.Context, uuid.UUID) (accounts.Overview, error) {
	return accounts.Overview{ConnectionID: f.conn}, f.err
}

func (f *fake) EnqueueID(_ context.Context, _ string, _ uuid.UUID, args any, key string) (uuid.UUID, bool, error) {
	f.args, f.key = args, key
	return f.id, false, nil // false — такой импорт уже идёт: вернулся его id
}

func TestStart(t *testing.T) {
	ctx, ws, conn, id := context.Background(), uuid.New(), uuid.New(), uuid.New()
	f := &fake{conn: conn, id: id}
	s := &Service{Accounts: f, Jobs: f}
	if got, err := s.Start(ctx, ws, false); err != nil || got != id || f.args != (tasks.ImportCards{ConnectionID: conn, SkipReviews: true}) || f.key != "import_cards:"+conn.String() {
		t.Fatalf("cards: %v %v %+v", got, err, f)
	}
	if got, err := s.Start(ctx, ws, true); err != nil || got != id || f.args != (tasks.ImportReviews{ConnectionID: conn}) || f.key != "import_reviews:"+conn.String() {
		t.Fatalf("reviews: %v %v %+v", got, err, f)
	}
	f.id = uuid.Nil
	if _, err := s.Start(ctx, ws, true); !errors.Is(err, ErrBusy) {
		t.Fatalf("busy: %v", err)
	}
	f.err = errors.New("db down")
	if _, err := s.Start(ctx, ws, true); !errors.Is(err, f.err) {
		t.Fatalf("db: %v", err)
	}
}
