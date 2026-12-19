//go:build s3live

package s3

import (
	"context"
	"io"
	"testing"
	"time"
)

// Проверка на настоящем хранилище (префикс окружения из S3_PREFIX):
// set -a; . ./.env.local; set +a; go test -tags s3live ./internal/gateway/s3/
func TestLivePutGet(t *testing.T) {
	cfg, ok := FromEnv()
	if !ok {
		t.Skip("S3_* не заданы")
	}
	c := New(cfg, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	key := c.Key("selftest/s3-client.txt")
	if err := c.Put(ctx, key, "text/plain", []byte("ok "+time.Now().UTC().Format(time.RFC3339))); err != nil {
		t.Fatal(err)
	}
	body, ctype, err := c.Get(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	data, _ := io.ReadAll(body)
	if len(data) < 3 || string(data[:2]) != "ok" || ctype != "text/plain" {
		t.Fatalf("got %q %q", data, ctype)
	}
	if _, _, err := c.Get(ctx, c.Key("selftest/missing")); err != ErrNotFound {
		t.Fatalf("missing: %v", err)
	}
}
