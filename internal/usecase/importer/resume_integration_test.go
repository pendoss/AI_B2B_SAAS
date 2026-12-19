//go:build integration

package importer_test

// Импорт на настоящем Postgres: сбой посреди прогона, продолжение с сохраненного
// курсора, отказ WB и битые карточки. Клиент WB подменен сценарием ответов.

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/db"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/gateway/wb"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/accounts"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/jobs"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/testdb"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/importer"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/session"
)

// scriptedWB отдает страницы по номеру из курсора, записывает запрошенные номера
// и один раз падает на странице failAt.
type scriptedWB struct {
	pages   pages
	failAt  int
	failErr error
	asked   []int
}

func (s *scriptedWB) ListCards(ctx context.Context, after wb.CardsCursor) (wb.CardsPage, error) {
	i := int(after.NmID)
	s.asked = append(s.asked, i)
	if s.failErr != nil && i == s.failAt {
		err := s.failErr
		s.failErr = nil
		return wb.CardsPage{}, err
	}
	return s.pages.ListCards(ctx, after)
}

type shop struct {
	pdb          *db.DB
	cat          *catalog.Repo
	toks         *testdb.Tokens
	workspaceID  uuid.UUID
	connectionID uuid.UUID
}

// openShop входит продавцом и возвращает его пространство и подключение.
func openShop(t *testing.T) shop {
	t.Helper()
	ctx := context.Background()
	pdb := testdb.Open(t)
	toks := testdb.NewTokens()
	svc := &session.Service{DB: pdb, Repo: accounts.New(pdb), Tokens: toks, Jobs: jobs.New(pdb),
		NewWB: func(string, bool) session.WBClient { return loginWB{} }}
	login, err := svc.Login(ctx, testdb.WBToken("seller-1", wb.ScopeContent, wb.ScopeFeedbacks), "")
	if err != nil {
		t.Fatal(err)
	}
	o, err := accounts.New(pdb).Overview(ctx, login.WorkspaceID)
	if err != nil {
		t.Fatal(err)
	}
	return shop{pdb: pdb, cat: catalog.New(pdb), toks: toks, workspaceID: login.WorkspaceID, connectionID: o.ConnectionID}
}

func (s shop) importer(src importer.CardLister) *importer.Importer {
	return &importer.Importer{DB: s.pdb, Catalog: s.cat, Tokens: s.toks,
		NewWB: func(string, bool) importer.CardLister { return src }}
}

func (s shop) statuses(t *testing.T) map[int64]string {
	t.Helper()
	items, _, err := s.cat.List(context.Background(), catalog.ListQuery{WorkspaceID: s.workspaceID, Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	out := map[int64]string{}
	for _, it := range items {
		out[it.NmID] = it.Status
	}
	return out
}

func TestImportResumesFromSavedCursor(t *testing.T) {
	ctx := context.Background()
	s := openShop(t)

	// Прошлый полный импорт оставил товар 999, в новой выдаче WB его нет.
	old := uuid.Must(uuid.NewV7())
	if err := s.importer(pages{{card(999, "Старый")}}).ImportCards(ctx, old, s.workspaceID, s.connectionID); err != nil {
		t.Fatal(err)
	}

	src := &scriptedWB{
		pages:  pages{{card(101, "Куртка"), card(102, "Шапка")}, {card(103, "Шарф")}, {card(104, "Варежки")}},
		failAt: 1, failErr: fmt.Errorf("%w: status 502", wb.ErrUnavailable),
	}
	im := s.importer(src)
	run := uuid.Must(uuid.NewV7())

	// Первая попытка: первая страница сохранена, на второй WB недоступен.
	err := im.ImportCards(ctx, run, s.workspaceID, s.connectionID)
	if !errors.Is(err, wb.ErrUnavailable) || errors.Is(err, importer.ErrPermanent) {
		t.Fatalf("сбой WB должен быть временной ошибкой: %v", err)
	}
	r, found, _ := s.cat.GetRun(ctx, run)
	if !found || r.Status != "running" || r.Added != 2 || r.FinishedAt != nil {
		t.Fatalf("прогон после сбоя = %+v", r)
	}
	if st := s.statuses(t); len(st) != 3 || st[101] != "active" || st[102] != "active" {
		t.Fatalf("товары после сбоя = %v", st)
	}

	// Повтор задачи с тем же id: первая страница заново не запрашивается.
	src.asked = nil
	if err := im.ImportCards(ctx, run, s.workspaceID, s.connectionID); err != nil {
		t.Fatal(err)
	}
	if len(src.asked) != 2 || src.asked[0] != 1 || src.asked[1] != 2 {
		t.Fatalf("после продолжения запрошены страницы %v, ожидались [1 2]", src.asked)
	}
	r, _, _ = s.cat.GetRun(ctx, run)
	if r.Status != "done" || r.Added != 4 || r.Updated != 0 || r.Failed != 0 || r.FinishedAt == nil {
		t.Fatalf("прогон после продолжения = %+v", r)
	}
	// Продолженный прогон не видел первую страницу целиком, поэтому ничего не архивирует.
	st := s.statuses(t)
	if len(st) != 5 || st[999] != "active" || r.Archived != 0 {
		t.Fatalf("товары = %v, archived = %d", st, r.Archived)
	}
}

func TestImportStopsWhenWBRejectsToken(t *testing.T) {
	ctx := context.Background()
	s := openShop(t)
	if err := s.importer(pages{{card(101, "Куртка")}}).ImportCards(ctx, uuid.Must(uuid.NewV7()), s.workspaceID, s.connectionID); err != nil {
		t.Fatal(err)
	}

	for name, wbErr := range map[string]error{"401": wb.ErrUnauthorized, "403": wb.ErrForbidden} {
		run := uuid.Must(uuid.NewV7())
		src := &scriptedWB{pages: pages{{card(102, "Шапка")}}, failAt: 0, failErr: wbErr}
		err := s.importer(src).ImportCards(ctx, run, s.workspaceID, s.connectionID)
		if !errors.Is(err, importer.ErrPermanent) {
			t.Fatalf("%s: ожидалась постоянная ошибка, получили %v", name, err)
		}
		r, _, _ := s.cat.GetRun(ctx, run)
		if r.Status != "failed" || r.FinishedAt == nil {
			t.Fatalf("%s: прогон = %+v", name, r)
		}
		var msg string
		_ = s.pdb.Pool.QueryRow(ctx, `SELECT errors->0->>'message' FROM sync_runs WHERE id = $1`, run).Scan(&msg)
		if msg != "Wildberries отклонил токен" {
			t.Fatalf("%s: текст ошибки = %q", name, msg)
		}
	}
	// Отказ WB не трогает уже импортированные товары.
	if st := s.statuses(t); len(st) != 1 || st[101] != "active" {
		t.Fatalf("товары = %v", st)
	}
}

func TestImportWithoutStoredToken(t *testing.T) {
	ctx := context.Background()
	s := openShop(t)
	delete(s.toks.Raw, s.workspaceID)
	run := uuid.Must(uuid.NewV7())
	err := s.importer(pages{{card(101, "Куртка")}}).ImportCards(ctx, run, s.workspaceID, s.connectionID)
	if !errors.Is(err, importer.ErrPermanent) {
		t.Fatalf("err = %v", err)
	}
	// Прогон закрыт ошибкой: кабинет видит, что обновление не удалось, а не ждёт его вечно.
	if r, found, _ := s.cat.GetRun(ctx, run); !found || r.Status != "failed" {
		t.Fatalf("прогон = %+v %v", r, found)
	}
}

func TestImportSkipsBrokenCards(t *testing.T) {
	ctx := context.Background()
	s := openShop(t)
	run := uuid.Must(uuid.NewV7())
	src := pages{{card(101, "Куртка"), card(0, "Без номера"), card(102, "Шапка")}}
	if err := s.importer(src).ImportCards(ctx, run, s.workspaceID, s.connectionID); err != nil {
		t.Fatal(err)
	}
	r, _, _ := s.cat.GetRun(ctx, run)
	if r.Status != "done" || r.Added != 2 || r.Failed != 1 {
		t.Fatalf("прогон = %+v", r)
	}
	if st := s.statuses(t); len(st) != 2 {
		t.Fatalf("товары = %v", st)
	}
}

// Правки продавца живут в отдельных таблицах: повторный импорт их не затирает (БП-4).
func TestImportKeepsSellerEdits(t *testing.T) {
	ctx := context.Background()
	s := openShop(t)
	im := s.importer(pages{{card(101, "Куртка", "https://cdn/1.webp")}})
	if err := im.ImportCards(ctx, uuid.Must(uuid.NewV7()), s.workspaceID, s.connectionID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pdb.Pool.Exec(ctx, `INSERT INTO product_overrides (product_id, is_visible, title)
		SELECT id, true, 'Куртка от продавца' FROM products WHERE external_id = 101`); err != nil {
		t.Fatal(err)
	}

	// На WB название изменилось.
	im = s.importer(pages{{card(101, "Куртка новая", "https://cdn/1.webp")}})
	run := uuid.Must(uuid.NewV7())
	if err := im.ImportCards(ctx, run, s.workspaceID, s.connectionID); err != nil {
		t.Fatal(err)
	}
	r, _, _ := s.cat.GetRun(ctx, run)
	if r.Updated != 1 {
		t.Fatalf("прогон = %+v", r)
	}
	items, _, _ := s.cat.List(ctx, catalog.ListQuery{WorkspaceID: s.workspaceID, Limit: 10})
	if len(items) != 1 || items[0].Title != "Куртка от продавца" || !items[0].Visible {
		t.Fatalf("товар = %+v", items)
	}
	var source string
	_ = s.pdb.Pool.QueryRow(ctx, `SELECT title FROM products WHERE external_id = 101`).Scan(&source)
	if source != "Куртка новая" {
		t.Fatalf("данные WB = %q", source)
	}
}
