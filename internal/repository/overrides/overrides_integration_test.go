//go:build integration

package overrides_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/db"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/overrides"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/testdb"
)

// shop — пространство с подключением и товарами; status по nmID.
func shop(t *testing.T, pdb *db.DB, statuses map[int64]string) (uuid.UUID, map[int64]uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	ws, conn := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	exec := func(sql string, args ...any) {
		if _, err := pdb.Pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO workspaces (id, name) VALUES ($1, 'x')`, ws)
	exec(`INSERT INTO marketplace_connections (id, workspace_id, marketplace, is_sandbox, external_seller_id)
		VALUES ($1, $2, 'wb', false, $3)`, conn, ws, conn.String())
	ids := map[int64]uuid.UUID{}
	for nm, status := range statuses {
		ids[nm] = uuid.Must(uuid.NewV7())
		exec(`INSERT INTO products (id, workspace_id, connection_id, external_id, title, source_hash, status)
			VALUES ($1, $2, $3, $4, 't', '\x00', $5)`, ids[nm], ws, conn, nm, status)
	}
	return ws, ids
}

func rows(t *testing.T, pdb *db.DB) int {
	var n int
	if err := pdb.Pool.QueryRow(context.Background(), `SELECT count(*) FROM product_overrides`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestSetVisible(t *testing.T) {
	ctx := context.Background()
	pdb := testdb.Open(t)
	r := overrides.New(pdb)
	ws, ids := shop(t, pdb, map[int64]string{1: "active", 2: "archived"})
	other, _ := shop(t, pdb, map[int64]string{9: "active"})

	status, written, found, err := r.SetVisible(ctx, ws, ids[1], true)
	if err != nil || !found || !written || status != "active" {
		t.Fatalf("show: %q %v %v %v", status, written, found, err)
	}
	var before, after string
	_ = pdb.Pool.QueryRow(ctx, `SELECT updated_at::text FROM product_overrides WHERE product_id = $1`, ids[1]).Scan(&before)
	if _, _, _, err := r.SetVisible(ctx, ws, ids[1], false); err != nil {
		t.Fatal(err)
	}
	var visible bool
	_ = pdb.Pool.QueryRow(ctx, `SELECT is_visible, updated_at::text FROM product_overrides WHERE product_id = $1`, ids[1]).Scan(&visible, &after)
	if visible || after < before {
		t.Fatalf("hide: visible=%v updated %s → %s", visible, before, after)
	}

	// Архивный: показать — ничего не записано, скрыть — можно.
	status, written, found, _ = r.SetVisible(ctx, ws, ids[2], true)
	if !found || written || status != "archived" {
		t.Fatalf("archived show: %q %v %v", status, written, found)
	}
	if _, written, _, _ := r.SetVisible(ctx, ws, ids[2], false); !written {
		t.Fatal("archived hide must be written")
	}

	// Чужое пространство и несуществующий id — not found, строк не прибавилось.
	n := rows(t, pdb)
	for _, id := range []uuid.UUID{ids[1], uuid.Must(uuid.NewV7())} {
		if _, _, found, err := r.SetVisible(ctx, other, id, true); found || err != nil {
			t.Fatalf("foreign %v: found=%v err=%v", id, found, err)
		}
	}
	if rows(t, pdb) != n {
		t.Fatal("foreign product got an override row")
	}
}

// Отзывы товара выключаются отдельно от самого товара; по умолчанию включены.
func TestSetReviewsVisible(t *testing.T) {
	ctx := context.Background()
	pdb := testdb.Open(t)
	r := overrides.New(pdb)
	ws, ids := shop(t, pdb, map[int64]string{1: "active"})
	other, _ := shop(t, pdb, map[int64]string{9: "active"})
	check := func(visible, reviews bool) {
		t.Helper()
		d, _, err := catalog.New(pdb).Get(ctx, ws, ids[1])
		if err != nil || d.Visible != visible || d.ReviewsVisible != reviews {
			t.Fatalf("товар %v, отзывы %v (%v), нужно %v и %v", d.Visible, d.ReviewsVisible, err, visible, reviews)
		}
	}
	check(false, true)
	if found, err := r.SetReviewsVisible(ctx, ws, ids[1], false); !found || err != nil {
		t.Fatalf("off: %v %v", found, err)
	}
	check(false, false)
	if _, _, _, err := r.SetVisible(ctx, ws, ids[1], true); err != nil {
		t.Fatal(err)
	}
	check(true, false)
	if found, err := r.SetReviewsVisible(ctx, ws, ids[1], true); !found || err != nil {
		t.Fatalf("on: %v %v", found, err)
	}
	check(true, true)
	if found, err := r.SetReviewsVisible(ctx, other, ids[1], false); found || err != nil {
		t.Fatalf("чужой товар: %v %v", found, err)
	}
	check(true, true)
}

func TestSetVisibleMany(t *testing.T) {
	ctx := context.Background()
	pdb := testdb.Open(t)
	r := overrides.New(pdb)
	ws, ids := shop(t, pdb, map[int64]string{1: "active", 2: "active", 3: "archived"})
	other, otherIDs := shop(t, pdb, map[int64]string{9: "active"})

	// Скрыть все, когда строк нет: ничего не меняется и строк не появляется.
	if n, err := r.SetVisibleMany(ctx, ws, nil, false); n != 0 || err != nil || rows(t, pdb) != 0 {
		t.Fatalf("hide none: %d %v", n, err)
	}
	// Показать все: только активные, повтор — 0.
	if n, _ := r.SetVisibleMany(ctx, ws, nil, true); n != 2 {
		t.Fatalf("show all = %d", n)
	}
	if n, _ := r.SetVisibleMany(ctx, ws, nil, true); n != 0 {
		t.Fatalf("show all again = %d", n)
	}
	// По списку: чужой id пропускается.
	if n, _ := r.SetVisibleMany(ctx, ws, []uuid.UUID{ids[1], otherIDs[9]}, false); n != 1 {
		t.Fatalf("hide list = %d", n)
	}
	if n, _ := r.SetVisibleMany(ctx, other, nil, true); n != 1 {
		t.Fatalf("other show all = %d", n)
	}
	// «Скрыть все» второго продавца не трогает первого.
	if n, _ := r.SetVisibleMany(ctx, other, nil, false); n != 1 {
		t.Fatalf("other hide all = %d", n)
	}
	var visible int
	_ = pdb.Pool.QueryRow(ctx, `SELECT count(*) FROM product_overrides o JOIN products p ON p.id = o.product_id
		WHERE p.workspace_id = $1 AND o.is_visible`, ws).Scan(&visible)
	if visible != 1 {
		t.Fatalf("first seller visible = %d", visible)
	}
}
