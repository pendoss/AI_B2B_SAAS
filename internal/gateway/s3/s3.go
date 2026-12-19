// Package s3 — минимальный клиент S3 (MinIO) на стандартной библиотеке: положить и прочитать
// объект. Подпись — AWS Signature Version 4, адреса — path-style (endpoint/bucket/key).
// Отдельная библиотека не нужна: из S3 используются две операции.
package s3

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
)

// Config — подключение; FromEnv читает S3_* из окружения (app.toml: [envs.*], [secrets]).
type Config struct {
	Endpoint  string // https://s3.example.org[:port]
	Bucket    string
	Prefix    string // wb_seller_site_creator/env/<env>
	AccessKey string
	SecretKey string
	Region    string
}

func FromEnv() (Config, bool) {
	c := Config{Bucket: os.Getenv("S3_BUCKET"), Prefix: strings.Trim(os.Getenv("S3_PREFIX"), "/"),
		AccessKey: os.Getenv("S3_ACCESS_KEY"), SecretKey: os.Getenv("S3_SECRET_KEY"), Region: "us-east-1"}
	host := os.Getenv("S3_ENDPOINT")
	if host == "" || c.Bucket == "" || c.AccessKey == "" || c.SecretKey == "" {
		return c, false
	}
	scheme := "https"
	if os.Getenv("S3_USE_SSL") == "false" {
		scheme = "http"
	}
	if p := os.Getenv("S3_PORT"); p != "" && p != "443" && p != "80" {
		host += ":" + p
	}
	c.Endpoint = scheme + "://" + host
	return c, true
}

type Client struct {
	cfg  Config
	http *http.Client
	now  func() time.Time
}

func New(cfg Config, hc *http.Client) *Client {
	if hc == nil {
		hc = http.DefaultClient
	}
	return &Client{cfg: cfg, http: hc, now: time.Now}
}

// Key — полный ключ объекта с префиксом окружения.
func (c *Client) Key(rel string) string {
	if c.cfg.Prefix == "" {
		return rel
	}
	return c.cfg.Prefix + "/" + rel
}

var ErrNotFound = errors.New("s3: not found")

// Put кладёт объект (key — полный, с префиксом).
func (c *Client) Put(ctx context.Context, key, contentType string, body []byte) error {
	res, err := c.do(ctx, http.MethodPut, key, body, map[string]string{"Content-Type": contentType})
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return fmt.Errorf("s3 put %s: %d %s", key, res.StatusCode, msg)
	}
	return nil
}

// Get открывает объект; закрыть тело — забота вызывающего.
func (c *Client) Get(ctx context.Context, key string) (io.ReadCloser, string, error) {
	res, err := c.do(ctx, http.MethodGet, key, nil, nil)
	if err != nil {
		return nil, "", err
	}
	switch {
	case res.StatusCode == http.StatusNotFound:
		res.Body.Close()
		return nil, "", ErrNotFound
	case res.StatusCode/100 != 2:
		res.Body.Close()
		return nil, "", fmt.Errorf("s3 get %s: %d", key, res.StatusCode)
	}
	return res.Body, res.Header.Get("Content-Type"), nil
}

func (c *Client) do(ctx context.Context, method, key string, body []byte, headers map[string]string) (*http.Response, error) {
	u, err := url.Parse(c.cfg.Endpoint + "/" + c.cfg.Bucket + "/" + key)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	Sign(req, body, c.cfg.AccessKey, c.cfg.SecretKey, c.cfg.Region, c.now())
	return c.http.Do(req)
}

const service = "s3"

// Sign подписывает запрос по AWS SigV4: заголовки host, x-amz-date, x-amz-content-sha256
// и все уже выставленные x-amz-*, range и content-type.
func Sign(req *http.Request, body []byte, accessKey, secretKey, region string, now time.Time) {
	t := now.UTC()
	amzDate, day := t.Format("20060102T150405Z"), t.Format("20060102")
	payload := sha256.Sum256(body)
	req.Header.Set("x-amz-date", amzDate)
	req.Header.Set("x-amz-content-sha256", hex.EncodeToString(payload[:]))

	names := []string{"host"}
	values := map[string]string{"host": req.URL.Host}
	for k, v := range req.Header {
		lk := strings.ToLower(k)
		if strings.HasPrefix(lk, "x-amz-") || lk == "range" || lk == "content-type" {
			names = append(names, lk)
			values[lk] = strings.TrimSpace(strings.Join(v, ","))
		}
	}
	sort.Strings(names)
	var canonHeaders strings.Builder
	for _, n := range names {
		canonHeaders.WriteString(n + ":" + values[n] + "\n")
	}
	signed := strings.Join(names, ";")
	canonical := strings.Join([]string{req.Method, req.URL.EscapedPath(), req.URL.RawQuery, canonHeaders.String(), signed, hex.EncodeToString(payload[:])}, "\n")
	scope := day + "/" + region + "/" + service + "/aws4_request"
	sum := sha256.Sum256([]byte(canonical))
	toSign := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + scope + "\n" + hex.EncodeToString(sum[:])
	key := hmacSHA([]byte("AWS4"+secretKey), day)
	for _, part := range []string{region, service, "aws4_request"} {
		key = hmacSHA(key, part)
	}
	sig := hex.EncodeToString(hmacSHA(key, toSign))
	req.Header.Set("Authorization", fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s", accessKey, scope, signed, sig))
}

func hmacSHA(key []byte, data string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(data))
	return h.Sum(nil)
}
