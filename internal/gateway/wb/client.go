package wb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// API — сервис WB; у каждого свой хост, лимиты и категория токена.
type API string

const (
	APIContent   API = "content"
	APIFeedbacks API = "feedbacks"
	APICommon    API = "common"
)

var (
	ErrUnauthorized = errors.New("wb: token rejected (401)")
	ErrForbidden    = errors.New("wb: token category does not match API (403)")
	ErrRateLimited  = errors.New("wb: rate limited")
	ErrUnavailable  = errors.New("wb: api unavailable")
)

// Hosts — базовые адреса API; в тестах подменяются на httptest.
type Hosts map[API]string

func DefaultHosts(sandbox bool) Hosts {
	if sandbox {
		return Hosts{
			APIContent:   "https://content-api-sandbox.wildberries.ru",
			APIFeedbacks: "https://feedbacks-api-sandbox.wildberries.ru",
			APICommon:    "https://common-api.wildberries.ru",
		}
	}
	return Hosts{
		APIContent:   "https://content-api.wildberries.ru",
		APIFeedbacks: "https://feedbacks-api.wildberries.ru",
		APICommon:    "https://common-api.wildberries.ru",
	}
}

// Client — клиент одного продавца (один токен). Безопасен для конкурентного использования.
// Запрос проходит цепочку декораторов: повторы по стратегии → интервал между
// запросами к API → одна HTTP-попытка.
type Client struct {
	http       *http.Client
	token      string
	hosts      Hosts
	maxRetries int
	policy     RetryPolicy
	sleep      func(context.Context, time.Duration) error

	limiter *limiter
	sender  sender
}

type Option func(*Client)

func WithHosts(h Hosts) Option    { return func(c *Client) { c.hosts = h } }
func WithMaxRetries(n int) Option { return func(c *Client) { c.maxRetries = n } }

// WithRetryPolicy заменяет стратегию повторов (по умолчанию — Exponential с паузой 1 с).
func WithRetryPolicy(p RetryPolicy) Option { return func(c *Client) { c.policy = p } }

func withSleep(f func(context.Context, time.Duration) error) Option {
	return func(c *Client) { c.sleep = f }
}

func NewClient(httpClient *http.Client, token string, sandbox bool, opts ...Option) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	c := &Client{http: httpClient, token: token, hosts: DefaultHosts(sandbox), maxRetries: 4, sleep: sleepCtx}
	for _, o := range opts {
		o(c)
	}
	if c.policy == nil {
		c.policy = Exponential{Base: time.Second, MaxRetries: c.maxRetries}
	}
	c.limiter = newLimiter(c.sleep)
	c.sender = retrying{
		next:   limited{next: httpSender{http: c.http, token: c.token, hosts: c.hosts}, limiter: c.limiter},
		policy: c.policy,
		sleep:  c.sleep,
	}
	return c
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// wait выдерживает минимальный интервал между запросами к одному API.
func (c *Client) wait(ctx context.Context, api API) error { return c.limiter.wait(ctx, api) }

// do отправляет запрос через цепочку декораторов и декодирует ответ в out.
func (c *Client) do(ctx context.Context, api API, method, path string, body, out any) error {
	var payload []byte
	if body != nil {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return err
		}
	}
	data, err := c.sender.send(ctx, call{api: api, method: method, path: path, body: payload})
	if err != nil {
		return err
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("wb: decode %s: %w", path, err)
	}
	return nil
}

// Ping проверяет токен и соответствие категории сервису.
func (c *Client) Ping(ctx context.Context, api API) error {
	var r struct {
		Status string `json:"Status"`
	}
	if err := c.do(ctx, api, http.MethodGet, "/ping", nil, &r); err != nil {
		return err
	}
	if r.Status != "OK" {
		return fmt.Errorf("%w: ping status %q", ErrUnavailable, r.Status)
	}
	return nil
}

// SellerInfo — название продавца и торговая марка.
type SellerInfo struct {
	Name      string `json:"name"`
	SID       string `json:"sid"`
	TradeMark string `json:"tradeMark"`
}

func (c *Client) SellerInfo(ctx context.Context) (SellerInfo, error) {
	var s SellerInfo
	err := c.do(ctx, APICommon, http.MethodGet, "/api/v1/seller-info", nil, &s)
	return s, err
}

// DisplayName — что показать продавцу как название магазина.
func (s SellerInfo) DisplayName() string {
	if s.TradeMark != "" {
		return s.TradeMark
	}
	return s.Name
}
