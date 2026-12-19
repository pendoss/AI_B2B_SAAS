// Package wb — клиент API Wildberries для продавца: разбор токена, ping,
// сведения о продавце, карточки. Только стандартная библиотека; HTTP-клиент
// с трейсингом передаётся снаружи (obs.HTTPClient()).
package wb

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// Scope — категория доступа токена WB, бит в поле s JWT.
type Scope uint

// Биты по документации WB (dev.wildberries.ru, «Информация об API»).
const (
	ScopeContent     Scope = 1
	ScopeAnalytics   Scope = 2
	ScopePrices      Scope = 3
	ScopeMarketplace Scope = 4
	ScopeStatistics  Scope = 5
	ScopePromotion   Scope = 6
	ScopeFeedbacks   Scope = 7
	ScopeChat        Scope = 9
	ScopeSupplies    Scope = 10
	ScopeReturns     Scope = 11
	ScopeDocuments   Scope = 12
	ScopeFinance     Scope = 13
	ScopeUsers       Scope = 16
	ScopeReadOnly    Scope = 30
)

var scopeNames = map[Scope]string{
	ScopeContent: "content", ScopeAnalytics: "analytics", ScopePrices: "prices",
	ScopeMarketplace: "marketplace", ScopeStatistics: "statistics", ScopePromotion: "promotion",
	ScopeFeedbacks: "feedbacks", ScopeChat: "chat", ScopeSupplies: "supplies",
	ScopeReturns: "returns", ScopeDocuments: "documents", ScopeFinance: "finance", ScopeUsers: "users",
}

// Kind — тип токена (поле acc).
type Kind int

const (
	KindBase     Kind = 1
	KindTest     Kind = 2
	KindPersonal Kind = 3
	KindService  Kind = 4
)

var (
	ErrMalformedToken = errors.New("wb: token is not a WB JWT")
	ErrMissingScopes  = errors.New("wb: token lacks required categories")
	ErrTokenExpired   = errors.New("wb: token expired")
)

// Claims — поля токена. Подпись не проверяется (ключа WB у нас нет), поэтому
// доверять им можно только после успешного Ping.
type Claims struct {
	TokenID   string
	SellerID  string // sid
	ExpiresAt time.Time
	Kind      Kind
	Sandbox   bool
	bits      uint64
}

func (c Claims) Has(s Scope) bool { return c.bits&(1<<uint(s)) != 0 }

func (c Claims) ReadOnly() bool { return c.Has(ScopeReadOnly) }

// Scopes — имена категорий доступа без признака «только чтение».
func (c Claims) Scopes() []string {
	var out []string
	for _, s := range []Scope{ScopeContent, ScopeAnalytics, ScopePrices, ScopeMarketplace, ScopeStatistics,
		ScopePromotion, ScopeFeedbacks, ScopeChat, ScopeSupplies, ScopeReturns, ScopeDocuments, ScopeFinance, ScopeUsers} {
		if c.Has(s) {
			out = append(out, scopeNames[s])
		}
	}
	return out
}

// Covers — есть ли в c все категории из other (для замены токена: новый не беднее старого).
func (c Claims) Covers(other Claims) bool {
	const mask = ^uint64(1 << uint(ScopeReadOnly))
	return other.bits&mask&^c.bits == 0
}

// MissingFor — каких из нужных категорий нет в токене.
func (c Claims) MissingFor(required ...Scope) []string {
	var out []string
	for _, s := range required {
		if !c.Has(s) {
			out = append(out, scopeNames[s])
		}
	}
	return out
}

// Last4 — последние 4 символа токена для показа в интерфейсе.
func Last4(raw string) string {
	raw = strings.TrimSpace(raw)
	if len(raw) <= 4 {
		return raw
	}
	return raw[len(raw)-4:]
}

// ParseToken разбирает payload JWT без проверки подписи.
func ParseToken(raw string, now time.Time) (Claims, error) {
	parts := strings.Split(strings.TrimSpace(raw), ".")
	if len(parts) != 3 {
		return Claims{}, ErrMalformedToken
	}
	payload, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return Claims{}, ErrMalformedToken
	}
	var p struct {
		ID  string `json:"id"`
		SID string `json:"sid"`
		Exp int64  `json:"exp"`
		S   uint64 `json:"s"`
		T   bool   `json:"t"`
		Acc int    `json:"acc"`
	}
	if err := json.Unmarshal(payload, &p); err != nil || p.SID == "" || p.Exp == 0 {
		return Claims{}, ErrMalformedToken
	}
	c := Claims{TokenID: p.ID, SellerID: p.SID, ExpiresAt: time.Unix(p.Exp, 0).UTC(), Kind: Kind(p.Acc), Sandbox: p.T, bits: p.S}
	if !c.ExpiresAt.After(now) {
		return c, ErrTokenExpired
	}
	return c, nil
}
