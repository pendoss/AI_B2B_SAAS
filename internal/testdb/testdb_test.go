//go:build integration

package testdb

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestUp(t *testing.T) {
	up, ok := Up("-- комментарий\n-- +goose Up\nCREATE TABLE a (id int);\n-- +goose Down\nDROP TABLE a;")
	if !ok || up != "\nCREATE TABLE a (id int);\n" {
		t.Fatalf("up = %q %v", up, ok)
	}
	if _, ok := Up("SELECT 1"); ok {
		t.Fatal("без раздела Up — ошибка")
	}
	if TestName("wbsite-api") != "wbsite-api_test" {
		t.Fatal("имя")
	}
}

// Локально тесты работают не в базе разработки: её данные после Open на месте.
func TestOpenLeavesDevDatabase(t *testing.T) {
	dev := os.Getenv("DB_DB_URL")
	if dev == "" || os.Getenv("CI") != "" {
		t.Skip("только локально, после larek dev up")
	}
	ctx := context.Background()
	c, err := pgx.Connect(ctx, dev)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close(ctx)
	count := func() (n int) {
		_ = c.QueryRow(ctx, `SELECT count(*) FROM workspaces`).Scan(&n)
		return n
	}
	before := count()
	pdb := Open(t)
	var name string
	if err := pdb.Pool.QueryRow(ctx, `SELECT current_database()`).Scan(&name); err != nil || name != TestName(c.Config().Database) {
		t.Fatalf("тесты в базе %q, ждали %q (%v)", name, TestName(c.Config().Database), err)
	}
	if _, err := pdb.Pool.Exec(ctx, `INSERT INTO workspaces (id, name) VALUES (gen_random_uuid(), 'тест')`); err != nil {
		t.Fatal(err)
	}
	if after := count(); after != before {
		t.Fatalf("база разработки изменилась: %d → %d", before, after)
	}
}
