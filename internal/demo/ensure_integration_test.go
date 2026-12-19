//go:build integration

package demo_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/demo"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/accounts"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/jobs"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/overrides"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/publishing"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/reviews"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/testdb"
	pubsvc "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/publishing"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/session"
)

// Первый старт создаёт и публикует демо; второй ничего не меняет (версия та же);
// на витрине — все отзывы, кроме скрытых; вход в демо открывает сессию без токена.
func TestEnsure(t *testing.T) {
	ctx := context.Background()
	pdb := testdb.Open(t)
	pub := &pubsvc.Service{Tx: pdb, Repo: publishing.New(pdb), Jobs: jobs.New(pdb)}
	s := &demo.Seeder{Tx: pdb, Accounts: accounts.New(pdb), Catalog: catalog.New(pdb),
		Overrides: overrides.New(pdb), Reviews: reviews.New(pdb), Publisher: pub}
	versions := func() int {
		var n int
		if err := pdb.Pool.QueryRow(ctx, `SELECT count(*) FROM site_versions WHERE site_id = $1`, demo.SiteID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for i := range 2 {
		if err := s.Ensure(ctx); err != nil {
			t.Fatalf("ensure %d: %v", i, err)
		}
		if versions() != 1 {
			t.Fatalf("ensure %d: версий %d, нужна одна", i, versions())
		}
	}

	_, manifest, ok, err := publishing.New(pdb).Published(ctx, demo.Slug)
	if err != nil || !ok {
		t.Fatalf("витрина /s/demo не опубликована: %v", err)
	}
	var m struct{ Products []struct{ NmID int64 } }
	_ = json.Unmarshal(manifest, &m)
	if len(m.Products) != 6 {
		t.Fatalf("товаров на витрине %d: %s", len(m.Products), manifest)
	}
	_, doc, ok, err := publishing.New(pdb).PublishedProduct(ctx, demo.Slug, 9000000106)
	if err != nil || !ok {
		t.Fatal("нет страницы кружки")
	}
	for _, want := range []string{"Отличная кружка", "Беру уже третью", "Цвет как на фото", `"author": "Анна"`, `"rating": {"count": 5, "value": 4.2}`} {
		if !strings.Contains(string(doc), want) {
			t.Fatalf("на странице кружки нет %s: %s", want, doc)
		}
	}
	if strings.Contains(string(doc), "Пришла со сколом") {
		t.Fatal("на витрине скрытый отзыв")
	}

	var runs int
	if err := pdb.Pool.QueryRow(ctx, `SELECT count(*) FROM sync_runs WHERE connection_id = $1 AND status = 'done' AND added = 6`, demo.ConnectionID).Scan(&runs); err != nil || runs != 1 {
		t.Fatalf("отчёт импорта: %d %v", runs, err)
	}

	sessions := &session.Service{DB: pdb, Repo: accounts.New(pdb), Now: time.Now}
	res, err := sessions.DemoLogin(ctx, "test")
	if err != nil || res.WorkspaceID != demo.WorkspaceID {
		t.Fatalf("demo login: %+v %v", res, err)
	}
	ws, _, ok, err := sessions.Resolve(ctx, auth.Hash(res.SessionToken))
	if err != nil || !ok || ws != demo.WorkspaceID || res.ExpiresAt.After(time.Now().Add(session.DemoTTL+time.Minute)) {
		t.Fatalf("resolve demo session: %v %v %v", ws, ok, err)
	}
}
