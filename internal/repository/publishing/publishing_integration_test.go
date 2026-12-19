//go:build integration

package publishing_test

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/publishing"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/testdb"
)

// Черновик для публикации: только видимые активные товары с правками продавца,
// фото — видимые, в порядке раскладки продавца.
func TestDraft(t *testing.T) {
	ctx := context.Background()
	pdb := testdb.Open(t)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pdb.Pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	ws, conn, site := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	exec(`INSERT INTO workspaces (id, name) VALUES ($1, 'x')`, ws)
	exec(`INSERT INTO marketplace_connections (id, workspace_id, marketplace, is_sandbox, external_seller_id) VALUES ($1, $2, 'wb', false, 's')`, conn, ws)
	exec(`INSERT INTO sites (id, workspace_id, slug, title) VALUES ($1, $2, 'sever', 'Север')`, site, ws)
	exec(`INSERT INTO pages (id, site_id, kind, path, title, blocks) VALUES ($1, $2, 'catalog', '/', 'Главная', '[]'), ($3, $2, 'product', '/p/:product', 'Товар', '[]')`,
		uuid.Must(uuid.NewV7()), site, uuid.Must(uuid.NewV7()))
	product := func(nm int64, status string, visible *bool) uuid.UUID {
		id := uuid.Must(uuid.NewV7())
		exec(`INSERT INTO products (id, workspace_id, connection_id, external_id, title, description, source_hash, status)
			VALUES ($1, $2, $3, $4::bigint, 'WB ' || $4::bigint, 'с WB', '\x00', $5)`, id, ws, conn, nm, status)
		if visible != nil {
			exec(`INSERT INTO product_overrides (product_id, is_visible) VALUES ($1, $2)`, id, *visible)
		}
		return id
	}
	yes, no := true, false
	jacket := product(1, "active", &yes)
	product(2, "active", &no)    // скрыт
	product(3, "active", nil)    // нет строки — скрыт
	product(4, "archived", &yes) // архивный — не публикуется
	product(5, "active", &yes)   // видимый, без фото
	exec(`UPDATE product_overrides SET title = 'Куртка', description = 'своё', description_source = 'custom' WHERE product_id = $1`, jacket)
	// Отзывы куртки: на витрину — все, кроме скрытых, закреплённый первым, затем новые;
	// рейтинг — по всем отзывам, в том числе скрытым.
	review := func(product uuid.UUID, ext string, rating int, day int, status string, pinned bool) {
		id := uuid.Must(uuid.NewV7())
		exec(`INSERT INTO reviews (id, workspace_id, product_id, external_id, rating, text, author_name, created_at_source)
			VALUES ($1, $2, $3, $4, $5, $4, 'Анна', $6)`, id, ws, product, ext, rating, time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC))
		if status != "" {
			exec(`INSERT INTO review_moderation (review_id, status, is_pinned) VALUES ($1, $2, $3)`, id, status, pinned)
		}
	}
	review(jacket, "старый-закреплён", 4, 1, "shown", true)
	review(jacket, "новый", 5, 3, "shown", false)
	review(jacket, "средний", 5, 2, "shown", false)
	review(jacket, "скрыт", 1, 4, "hidden", false)
	review(jacket, "не разобран", 2, 5, "", false)
	for i, url := range []string{"https://cdn/a", "https://cdn/b", "https://cdn/c"} {
		asset := uuid.Must(uuid.NewV7())
		exec(`INSERT INTO media_assets (id, workspace_id, origin, source_url) VALUES ($1, $2, 'wb', $3)`, asset, ws, url)
		exec(`INSERT INTO product_media (product_id, asset_id, workspace_id, source_position) VALUES ($1, $2, $3, $4)`, jacket, asset, ws, i)
		// Продавец: c первой, b скрыта.
		exec(`INSERT INTO product_media_layout (product_id, asset_id, workspace_id, position, is_visible) VALUES ($1, $2, $3, $4, $5)`,
			jacket, asset, ws, []int{1, 2, 0}[i], url != "https://cdn/b")
	}

	r := publishing.New(pdb)
	var d publishing.Draft
	if err := pdb.Do(ctx, func(ctx context.Context) (err error) { d, err = r.Draft(ctx, ws); return err }); err != nil {
		t.Fatal(err)
	}
	if d.Site.ID != site || d.Site.Slug != "sever" || len(d.Pages) != 2 || string(d.Site.Theme) != "{}" {
		t.Fatalf("site/pages = %+v %d", d.Site, len(d.Pages))
	}
	nm := []int64{}
	for _, p := range d.Products {
		nm = append(nm, p.NmID)
	}
	if !slices.Equal(nm, []int64{5, 1}) {
		t.Fatalf("products = %v", nm) // nmID по убыванию, как в кабинете
	}
	j := d.Products[1]
	if j.Title != "Куртка" || j.Description != "своё" || !slices.Equal(j.Photos, []string{"https://cdn/c", "https://cdn/a"}) {
		t.Fatalf("jacket = %+v", j)
	}
	texts := []string{}
	for _, rv := range j.Reviews {
		texts = append(texts, rv.Text)
	}
	if !slices.Equal(texts, []string{"старый-закреплён", "не разобран", "новый", "средний"}) || j.Reviews[0].Author != "Анна" {
		t.Fatalf("reviews = %+v", j.Reviews)
	}
	if j.Rating != 3.4 || j.ReviewCount != 5 || d.Products[0].ReviewCount != 0 || d.Products[0].Reviews != nil {
		t.Fatalf("rating = %v/%d, без отзывов = %v/%d", j.Rating, j.ReviewCount, d.Products[0].Rating, d.Products[0].ReviewCount)
	}
	if d.Products[0].Photos == nil || len(d.Products[0].Photos) != 0 {
		t.Fatalf("без фото — пустой список: %#v", d.Products[0].Photos)
	}

	// На каждую оценку — не больше 20 отзывов; отзывы товара выключены — их нет, рейтинг остаётся.
	for i := range 25 {
		review(jacket, fmt.Sprintf("много-%d", i), 3, 6, "", false)
	}
	jacketReviews := func() (shown, total int) {
		t.Helper()
		if err := pdb.Do(ctx, func(ctx context.Context) (err error) { d, err = r.Draft(ctx, ws); return err }); err != nil {
			t.Fatal(err)
		}
		return len(d.Products[1].Reviews), d.Products[1].ReviewCount
	}
	if shown, total := jacketReviews(); shown != 4+20 || total != 5+25 {
		t.Fatalf("предел на оценку: %d из %d", shown, total)
	}
	exec(`UPDATE product_overrides SET reviews_visible = false WHERE product_id = $1`, jacket)
	if shown, total := jacketReviews(); shown != 0 || total != 30 {
		t.Fatalf("отзывы выключены: %d из %d", shown, total)
	}

	// Другой вариант той же склейки (group_id) показывает её отзывы и рейтинг; без склейки (0) — нет.
	exec(`UPDATE products SET group_id = 0`)
	if jacketReviews(); d.Products[0].ReviewCount != 0 {
		t.Fatalf("товары без склейки делят отзывы: %+v", d.Products[0])
	}
	exec(`UPDATE products SET group_id = 7`)
	if jacketReviews(); len(d.Products[0].Reviews) != 24 || d.Products[0].ReviewCount != 30 || d.Products[0].Rating != d.Products[1].Rating {
		t.Fatalf("склейка: %d из %d, рейтинг %v", len(d.Products[0].Reviews), d.Products[0].ReviewCount, d.Products[0].Rating)
	}

	// Версия: номер max+1, документы товаров; UPDATE запрещён.
	v1, v2 := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	for i, v := range []uuid.UUID{v1, v2} {
		n, err := r.InsertVersion(ctx, v, site, []byte(`{"schema":"wbsite.site/1"}`), map[int64][]byte{1: []byte(`{"n":1}`), 5: []byte(`{"n":5}`)})
		if err != nil || n != i+1 {
			t.Fatalf("insert %d: %d %v", i, n, err)
		}
	}
	if err := r.Show(ctx, site, v2); err != nil {
		t.Fatal(err)
	}
	if _, err := pdb.Pool.Exec(ctx, `UPDATE site_versions SET number = 7 WHERE id = $1`, v1); err == nil {
		t.Fatal("версию можно изменить")
	}
	if id, doc, ok, err := r.PublishedProduct(ctx, "sever", 5); err != nil || !ok || id != v2 || string(doc) != `{"n": 5}` {
		t.Fatalf("published product: %v %s %v %v", id, doc, ok, err)
	}
	if _, _, ok, _ := r.PublishedProduct(ctx, "sever", 2); ok {
		t.Fatal("скрытый товар в версии")
	}
	list, err := r.Versions(ctx, ws)
	if err != nil || len(list) != 2 || list[0].Number != 2 || !list[0].Current || list[0].ProductsCount != 2 || list[1].Current {
		t.Fatalf("versions = %+v %v", list, err)
	}
	if ok, _ := r.Restore(ctx, uuid.Must(uuid.NewV7()), 1); ok {
		t.Fatal("чужое пространство откатило витрину")
	}
	if ok, _ := r.Restore(ctx, ws, 1); !ok {
		t.Fatal("restore")
	}
	if id, _, ok, _ := r.Published(ctx, "sever"); !ok || id != v1 {
		t.Fatalf("после отката показывается %v", id)
	}
	if ok, _ := r.Unpublish(ctx, ws); !ok {
		t.Fatal("unpublish")
	}
	if _, _, ok, _ := r.Published(ctx, "sever"); ok {
		t.Fatal("снятая витрина отдаётся")
	}
	if ok, _ := r.Unpublish(ctx, ws); ok {
		t.Fatal("повторное снятие")
	}
	var versions int
	_ = pdb.Pool.QueryRow(ctx, `SELECT count(*) FROM site_versions`).Scan(&versions)
	if versions != 2 {
		t.Fatalf("откат или снятие создали версию: %d", versions)
	}
}
