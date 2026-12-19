package s3

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Пример подписи GET из документации AWS (Signature V4 для S3, «GET Object»): те же ключи,
// дата и заголовки дают ту же подпись — значит, каноническая строка собрана верно.
func TestSignAWSExample(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "https://examplebucket.s3.amazonaws.com/test.txt", nil)
	req.Header.Set("Range", "bytes=0-9")
	Sign(req, nil, "AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", "us-east-1", time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC))
	want := "AWS4-HMAC-SHA256 Credential=AKIAIOSFODNN7EXAMPLE/20130524/us-east-1/s3/aws4_request, " +
		"SignedHeaders=host;range;x-amz-content-sha256;x-amz-date, Signature=f0e8bdb87c964420e857bd35b5d6ed310bd44f0170aba48dd91039c6036bdb41"
	if got := req.Header.Get("Authorization"); got != want {
		t.Fatalf("Authorization =\n%s\nwant\n%s", got, want)
	}
}

func TestPutGet(t *testing.T) {
	var gotPath, gotType, gotAuth string
	var stored []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		switch {
		case r.Method == http.MethodPut:
			gotPath, gotType = r.URL.Path, r.Header.Get("Content-Type")
			stored, _ = io.ReadAll(r.Body)
		case r.URL.Path == "/b/env/local/missing":
			w.WriteHeader(http.StatusNotFound)
		case r.URL.Path == "/b/env/local/broken":
			w.WriteHeader(http.StatusInternalServerError)
		default:
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(stored)
		}
	}))
	defer srv.Close()
	c := New(Config{Endpoint: srv.URL, Bucket: "b", Prefix: "env/local", AccessKey: "ak", SecretKey: "sk", Region: "us-east-1"}, srv.Client())
	ctx := context.Background()

	key := c.Key("workspaces/w/media/abc.png")
	if err := c.Put(ctx, key, "image/png", []byte("PNG")); err != nil {
		t.Fatal(err)
	}
	if gotPath != "/b/env/local/workspaces/w/media/abc.png" || gotType != "image/png" || !strings.Contains(gotAuth, "SignedHeaders=content-type;host;") {
		t.Fatalf("put: %s %s %s", gotPath, gotType, gotAuth)
	}
	body, ctype, err := c.Get(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(body)
	body.Close()
	if string(data) != "PNG" || ctype != "image/png" {
		t.Fatalf("get: %q %q", data, ctype)
	}
	if _, _, err := c.Get(ctx, c.Key("missing")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	if _, _, err := c.Get(ctx, c.Key("broken")); err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("broken: %v", err)
	}
}

func TestFromEnv(t *testing.T) {
	t.Setenv("S3_ENDPOINT", "s3.example.org")
	t.Setenv("S3_PORT", "9000")
	t.Setenv("S3_USE_SSL", "false")
	t.Setenv("S3_BUCKET", "b")
	t.Setenv("S3_PREFIX", "/env/local/")
	t.Setenv("S3_ACCESS_KEY", "ak")
	t.Setenv("S3_SECRET_KEY", "sk")
	c, ok := FromEnv()
	if !ok || c.Endpoint != "http://s3.example.org:9000" || c.Prefix != "env/local" {
		t.Fatalf("cfg = %+v %v", c, ok)
	}
	t.Setenv("S3_SECRET_KEY", "")
	if _, ok := FromEnv(); ok {
		t.Fatal("без ключа — не настроено")
	}
}
