//go:build integration

package importer_test

// Импорт не должен ходить по страницам бесконечно: WB может вернуть тот же курсор
// или не дойти до последней страницы.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/gateway/wb"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/importer"
)

// stuckWB всегда отдает одну и ту же страницу с тем же курсором, Done не наступает.
type stuckWB struct{ calls int }

func (s *stuckWB) ListCards(ctx context.Context, _ wb.CardsCursor) (wb.CardsPage, error) {
	s.calls++
	if err := ctx.Err(); err != nil {
		return wb.CardsPage{}, err
	}
	return wb.CardsPage{Cards: []wb.Card{card(101, "Куртка")}, Next: wb.CardsCursor{NmID: 1}}, nil
}

// endlessWB каждый раз сдвигает курсор на одну карточку, но последняя страница не наступает.
type endlessWB struct{ calls int }

func (e *endlessWB) ListCards(ctx context.Context, after wb.CardsCursor) (wb.CardsPage, error) {
	e.calls++
	if err := ctx.Err(); err != nil {
		return wb.CardsPage{}, err
	}
	nm := after.NmID + 1
	return wb.CardsPage{Cards: []wb.Card{card(nm, "Товар")}, Next: wb.CardsCursor{NmID: nm}}, nil
}

// runError — причина, которую продавец видит у прогона.
func (s shop) runError(t *testing.T, run uuid.UUID) string {
	t.Helper()
	var msg string
	_ = s.pdb.Pool.QueryRow(context.Background(), `SELECT errors->0->>'message' FROM sync_runs WHERE id = $1`, run).Scan(&msg)
	return msg
}

func TestImportStopsWhenCursorStuck(t *testing.T) {
	s := openShop(t)
	// Страховка: без защиты импорт не закончится сам.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	src := &stuckWB{}
	run := uuid.Must(uuid.NewV7())

	err := s.importer(src).ImportCards(ctx, run, s.workspaceID, s.connectionID)
	if !errors.Is(err, importer.ErrPermanent) {
		t.Errorf("ожидалась постоянная ошибка, получили %v", err)
	}
	if src.calls > 2 {
		t.Errorf("ListCards вызван %d раз, ожидалось не больше 2", src.calls)
	}
	r, _, _ := s.cat.GetRun(context.Background(), run)
	if r.Status != "failed" || r.FinishedAt == nil {
		t.Errorf("прогон = %+v", r)
	}
	if msg := s.runError(t, run); msg != "Wildberries вернул ту же страницу карточек повторно — импорт остановлен" {
		t.Fatalf("текст ошибки = %q", msg)
	}
}

func TestImportStopsAtPageCeiling(t *testing.T) {
	s := openShop(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Магазин ровно на потолок страниц импортируется целиком.
	im := s.importer(pages{{card(101, "Куртка")}, {card(102, "Шапка")}})
	im.MaxPages = 2
	if err := im.ImportCards(ctx, uuid.Must(uuid.NewV7()), s.workspaceID, s.connectionID); err != nil {
		t.Fatal(err)
	}

	src := &endlessWB{}
	im = s.importer(src)
	im.MaxPages = 3
	run := uuid.Must(uuid.NewV7())
	err := im.ImportCards(ctx, run, s.workspaceID, s.connectionID)
	if !errors.Is(err, importer.ErrPermanent) {
		t.Errorf("ожидалась постоянная ошибка, получили %v", err)
	}
	if src.calls != 3 {
		t.Errorf("ListCards вызван %d раз, ожидалось 3", src.calls)
	}
	r, _, _ := s.cat.GetRun(context.Background(), run)
	if r.Status != "failed" || r.FinishedAt == nil || r.Added != 3 || r.Archived != 0 {
		t.Errorf("прогон = %+v", r)
	}
	if msg := s.runError(t, run); msg != "Слишком много страниц карточек за один импорт — импорт остановлен" {
		t.Fatalf("текст ошибки = %q", msg)
	}
}
