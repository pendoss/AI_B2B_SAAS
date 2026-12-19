//go:build integration

package reviews_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/reviews"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/testdb"
)

// Импорт пишет отзыв к товару по nmID, кабинет видит его pending, показывает,
// закрепляет и скрывает; чужое пространство отзыва не видит.
func TestImportAndModerate(t *testing.T) {
	ctx := context.Background()
	pdb := testdb.Open(t)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pdb.Pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	ws, other, conn, product := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	exec(`INSERT INTO workspaces (id, name) VALUES ($1, 'x'), ($2, 'y')`, ws, other)
	exec(`INSERT INTO marketplace_connections (id, workspace_id, marketplace, is_sandbox, external_seller_id) VALUES ($1, $2, 'wb', false, 's')`, conn, ws)
	exec(`INSERT INTO products (id, workspace_id, connection_id, external_id, title, source_hash, status)
		VALUES ($1, $2, $3, 101, 'Куртка', '\x00', 'active')`, product, ws, conn)

	cat := catalog.New(pdb)
	upsert := func(ext string, nm int64, rating int, day int) catalog.UpsertResult {
		t.Helper()
		res, err := cat.UpsertReview(ctx, catalog.Review{ID: uuid.Must(uuid.NewV7()), ConnectionID: conn, ExternalID: ext, NmID: nm,
			Rating: rating, Text: ext, Author: "Анна", CreatedAt: time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC)})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	if upsert("a", 101, 5, 1) != catalog.Added || upsert("b", 101, 4, 2) != catalog.Added {
		t.Fatal("новые отзывы не добавлены")
	}
	if upsert("a", 101, 5, 1) != catalog.Unchanged || upsert("a", 101, 3, 1) != catalog.Updated {
		t.Fatal("повтор без изменений — Unchanged, с изменением — Updated")
	}
	if upsert("c", 999, 5, 3) != catalog.Unchanged {
		t.Fatal("отзыв к товару, которого нет, не пропущен")
	}

	repo := reviews.New(pdb)
	page, found, err := repo.List(ctx, ws, product, 0, 20)
	if err != nil || !found || page.Total != 2 || page.Shown != 2 || page.Items[0].Text != "b" || page.Items[0].Status != "pending" {
		t.Fatalf("list: %+v %v %v", page, found, err)
	}
	if _, found, _ := repo.List(ctx, other, product, 0, 20); found {
		t.Fatal("чужое пространство видит товар")
	}

	a := page.Items[1].ID
	if rv, ok, err := repo.Moderate(ctx, ws, a, "shown", true); err != nil || !ok || rv.Status != "shown" || !rv.Pinned || rv.Text != "a" {
		t.Fatalf("pin: %+v %v %v", rv, ok, err)
	}
	page, _, _ = repo.List(ctx, ws, product, 0, 20)
	if page.Shown != 2 || page.Items[0].ID != a {
		t.Fatalf("закреплённый — первым: %+v", page)
	}
	// Скрытый не может остаться закреплённым.
	if rv, ok, err := repo.Moderate(ctx, ws, a, "hidden", true); err != nil || !ok || rv.Status != "hidden" || rv.Pinned {
		t.Fatalf("hide: %+v %v %v", rv, ok, err)
	}
	if page, _, _ = repo.List(ctx, ws, product, 0, 20); page.Shown != 1 {
		t.Fatalf("скрытый не считается: %+v", page)
	}
	if _, ok, err := repo.Moderate(ctx, other, a, "shown", false); err != nil || ok {
		t.Fatalf("чужое пространство модерирует: %v %v", ok, err)
	}
}
