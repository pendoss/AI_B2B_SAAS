//go:build integration

// Package testdb — подключение к тестовой БД для интеграционных тестов.
//
// В CI (`larek test`, переменная CI) DB_DB_URL — одноразовая база: тесты работают в ней.
// Локально DB_DB_URL — база разработки (`larek dev up`), её тесты не трогают: рядом создаётся
// отдельная база <имя>_test, на неё накатываются migrations/*.sql (раздел goose Up), и
// накатываются заново, только когда файлы миграций изменились.
package testdb

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"

	"git.k.larek.tech/larek-tech/platform/go/db"
)

// Open подключается к тестовой базе и очищает таблицы приложения.
func Open(t *testing.T) *db.DB {
	t.Helper()
	dsn := os.Getenv("DB_DB_URL")
	if dsn == "" {
		t.Skip("DB_DB_URL не задан: запустите через larek test или после larek dev up")
	}
	if os.Getenv("CI") == "" {
		var err error
		if dsn, err = local(dsn); err != nil {
			t.Fatalf("тестовая база: %v", err)
		}
	}
	ctx := context.Background()
	pdb, err := db.Open(ctx, db.WithURL(dsn))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pdb.Close)
	if _, err := pdb.Pool.Exec(ctx, `TRUNCATE jobs, site_version_products, site_versions, pages, sites,
		review_moderation, product_media_layout, product_overrides, sync_runs, review_media, reviews,
		product_media, products, media_assets, marketplace_connections, sessions, workspaces CASCADE`); err != nil {
		t.Fatal(err)
	}
	return pdb
}

var (
	once    sync.Once
	testDSN string
	testErr error
)

// local — адрес отдельной тестовой базы рядом с базой разработки (готовится один раз на процесс).
func local(devDSN string) (string, error) {
	once.Do(func() { testDSN, testErr = prepare(context.Background(), devDSN) })
	return testDSN, testErr
}

// TestName — имя тестовой базы для базы разработки dev.
func TestName(dev string) string { return dev + "_test" }

func prepare(ctx context.Context, devDSN string) (string, error) {
	u, err := url.Parse(devDSN)
	if err != nil {
		return "", err
	}
	dev := strings.TrimPrefix(u.Path, "/")
	if dev == "" {
		return "", errors.New("в DB_DB_URL нет имени базы")
	}
	name := TestName(dev)
	admin, err := pgx.Connect(ctx, devDSN)
	if err != nil {
		return "", err
	}
	defer admin.Close(ctx)
	var exists bool
	if err := admin.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)`, name).Scan(&exists); err != nil {
		return "", err
	}
	if !exists {
		if _, err := admin.Exec(ctx, `CREATE DATABASE `+pgx.Identifier{name}.Sanitize()); err != nil {
			return "", fmt.Errorf("создать %s: %w", name, err)
		}
	}
	u.Path = "/" + name
	return u.String(), migrate(ctx, u.String())
}

// migrate накатывает схему на тестовую базу, если миграции изменились с прошлого раза.
func migrate(ctx context.Context, dsn string) error {
	ups, sum, err := migrations()
	if err != nil {
		return err
	}
	c, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer c.Close(ctx)
	var applied string
	_ = c.QueryRow(ctx, `SELECT sum FROM testdb_schema`).Scan(&applied) // нет таблицы — пустая база
	if applied == sum {
		return nil
	}
	steps := append([]string{`DROP SCHEMA public CASCADE; CREATE SCHEMA public;`}, ups...)
	steps = append(steps, `CREATE TABLE testdb_schema (sum text NOT NULL); INSERT INTO testdb_schema VALUES ('`+sum+`');`)
	for _, sql := range steps {
		if _, err := c.Exec(ctx, sql); err != nil { // без параметров — простой протокол, несколько команд разом
			return fmt.Errorf("миграция тестовой базы: %w", err)
		}
	}
	return nil
}

// migrations — разделы «goose Up» файлов migrations/*.sql по порядку и сумма всех файлов.
func migrations() ([]string, string, error) {
	_, self, _, _ := runtime.Caller(0)
	files, err := filepath.Glob(filepath.Join(filepath.Dir(self), "..", "..", "migrations", "*.sql"))
	if err != nil || len(files) == 0 {
		return nil, "", fmt.Errorf("нет миграций: %v", err)
	}
	sort.Strings(files)
	h := sha256.New()
	ups := make([]string, 0, len(files))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, "", err
		}
		h.Write(b)
		up, ok := Up(string(b))
		if !ok {
			return nil, "", fmt.Errorf("%s: нет раздела -- +goose Up", filepath.Base(f))
		}
		ups = append(ups, up)
	}
	return ups, hex.EncodeToString(h.Sum(nil)), nil
}

// Up — текст между «-- +goose Up» и «-- +goose Down» (метки StatementBegin/End — комментарии SQL).
func Up(migration string) (string, bool) {
	_, after, ok := strings.Cut(migration, "-- +goose Up")
	if !ok {
		return "", false
	}
	up, _, _ := strings.Cut(after, "-- +goose Down")
	return up, true
}
