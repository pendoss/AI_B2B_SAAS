//go:build integration

package importer_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/gateway/wb"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/accounts"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/jobs"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/testdb"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/importer"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/session"
)

type pages [][]wb.Card

func (p pages) ListCards(_ context.Context, after wb.CardsCursor) (wb.CardsPage, error) {
	i := int(after.NmID) // в тесте курсор — номер следующей страницы
	if i >= len(p) {
		return wb.CardsPage{Done: true}, nil
	}
	return wb.CardsPage{Cards: p[i], Next: wb.CardsCursor{NmID: int64(i + 1)}, Done: i == len(p)-1}, nil
}

func card(nm int64, title string, photos ...string) wb.Card {
	c := wb.Card{NmID: nm, ImtID: 1, Title: title, Brand: "Север", VendorCode: "A-" + title}
	for _, u := range photos {
		c.Photos = append(c.Photos, wb.Photo{Big: u})
	}
	return c
}

func TestImportCards(t *testing.T) {
	ctx := context.Background()
	pdb := testdb.Open(t)
	toks := testdb.NewTokens()
	tok := testdb.WBToken("seller-1", wb.ScopeContent, wb.ScopeFeedbacks)

	svc := &session.Service{DB: pdb, Repo: accounts.New(pdb), Tokens: toks, Jobs: jobs.New(pdb),
		NewWB: func(string, bool) session.WBClient { return loginWB{} }}
	login, err := svc.Login(ctx, tok, "")
	if err != nil {
		t.Fatal(err)
	}
	me, _ := svc.Me(ctx, login.WorkspaceID)
	_ = me
	o, err := accounts.New(pdb).Overview(ctx, login.WorkspaceID)
	if err != nil {
		t.Fatal(err)
	}

	cat := catalog.New(pdb)
	src := pages{
		{card(101, "Куртка", "https://cdn/1.webp", "https://cdn/2.webp"), card(102, "Шапка", "https://cdn/3.webp")},
		{card(103, "Шарф")},
	}
	im := &importer.Importer{DB: pdb, Catalog: cat, Tokens: toks,
		NewWB: func(string, bool) importer.CardLister { return src }}

	run1 := uuid.Must(uuid.NewV7())
	if err := im.ImportCards(ctx, run1, login.WorkspaceID, o.ConnectionID); err != nil {
		t.Fatal(err)
	}
	r1, _, _ := cat.GetRun(ctx, run1)
	if r1.Status != "done" || r1.Added != 3 || r1.Updated != 0 {
		t.Fatalf("run1 = %+v", r1)
	}
	items, total, err := cat.List(ctx, catalog.ListQuery{WorkspaceID: login.WorkspaceID, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || items[0].NmID != 103 || items[2].Photo != "https://cdn/1.webp" || items[2].PhotosCount != 2 || items[2].Visible {
		t.Fatalf("items = %+v", items)
	}

	// Повтор без изменений ничего не переписывает; пропавший 103 архивируется; у 101 сменились фото.
	src2 := pages{{card(101, "Куртка", "https://cdn/2.webp"), card(102, "Шапка", "https://cdn/3.webp")}}
	im.NewWB = func(string, bool) importer.CardLister { return src2 }
	run2 := uuid.Must(uuid.NewV7())
	if err := im.ImportCards(ctx, run2, login.WorkspaceID, o.ConnectionID); err != nil {
		t.Fatal(err)
	}
	r2, _, _ := cat.GetRun(ctx, run2)
	if r2.Added != 0 || r2.Updated != 1 || r2.Archived != 1 {
		t.Fatalf("run2 = %+v", r2)
	}
	items, _, _ = cat.List(ctx, catalog.ListQuery{WorkspaceID: login.WorkspaceID, Limit: 10})
	for _, it := range items {
		switch it.NmID {
		case 103:
			if it.Status != "archived" {
				t.Fatalf("103 must be archived: %+v", it)
			}
		case 101:
			if it.PhotosCount != 1 || it.Photo != "https://cdn/2.webp" {
				t.Fatalf("101 photos: %+v", it)
			}
		}
	}

	// Поиск и курсор.
	found, n, _ := cat.List(ctx, catalog.ListQuery{WorkspaceID: login.WorkspaceID, Search: "шап", Limit: 10})
	if n != 1 || found[0].NmID != 102 {
		t.Fatalf("search = %+v", found)
	}
	page2, _, _ := cat.List(ctx, catalog.ListQuery{WorkspaceID: login.WorkspaceID, Limit: 10, After: &catalog.ListCursor{NmID: 102}})
	if len(page2) != 1 || page2[0].NmID != 101 {
		t.Fatalf("cursor page = %+v", page2)
	}
	// Карточка целиком: только живые фото; чужое пространство товар не видит.
	var id101 uuid.UUID
	for _, it := range items {
		if it.NmID == 101 {
			id101 = it.ID
		}
	}
	d, ok, err := cat.Get(ctx, login.WorkspaceID, id101)
	if err != nil || !ok || d.NmID != 101 || d.Title != "Куртка" || d.Brand != "Север" || d.GroupID != 1 || d.Visible ||
		len(d.Photos) != 1 || d.Photos[0].URL != "https://cdn/2.webp" || !d.Photos[0].Visible || string(d.Characteristics) != "[]" {
		t.Fatalf("get = %+v ok=%v err=%v", d, ok, err)
	}
	if _, ok, err := cat.Get(ctx, uuid.Must(uuid.NewV7()), id101); ok || err != nil {
		t.Fatalf("foreign workspace: ok=%v err=%v", ok, err)
	}
	runs, _ := cat.RecentRuns(ctx, login.WorkspaceID, 5)
	if len(runs) != 2 || runs[0].ID != run2 {
		t.Fatalf("runs = %+v", runs)
	}
}

type loginWB struct{}

func (loginWB) Ping(context.Context, wb.API) error { return nil }
func (loginWB) SellerInfo(context.Context) (wb.SellerInfo, error) {
	return wb.SellerInfo{Name: "ИП Тест"}, nil
}
