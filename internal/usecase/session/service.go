// Package session — вход продавца по токену WB и текущее пространство.
package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/db"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/demo"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/gateway/wb"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/accounts"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/slug"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/tasks"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/tokens"
)

// Ошибки входа; хендлер превращает их в коды и тексты для продавца.
var (
	ErrBadToken      = errors.New("session: not a WB token")
	ErrTokenExpired  = errors.New("session: token expired")
	ErrTokenRejected = errors.New("session: WB rejected token")
	ErrWBUnavailable = errors.New("session: WB unavailable")
)

// MissingScopesError — в токене нет нужных категорий.
type MissingScopesError struct{ Missing []string }

func (e *MissingScopesError) Error() string {
	return "session: missing scopes " + strings.Join(e.Missing, ",")
}

type TokenStore interface {
	Put(ctx context.Context, workspaceID uuid.UUID, info tokens.WBTokenInfo, raw string) error
	Info(ctx context.Context, workspaceID uuid.UUID) (tokens.WBTokenInfo, error)
}

// Accounts — порт хранилища пространств, подключений, витрин и сессий.
// Реализация — repository/accounts.Repo (адаптер к Postgres).
type Accounts interface {
	FindConnection(ctx context.Context, sandbox bool, sellerID string) (accounts.Connection, bool, error)
	CreateWorkspace(ctx context.Context, w accounts.NewWorkspace) error
	SlugTaken(ctx context.Context, slug string) (bool, error)
	MarkConnectionActive(ctx context.Context, id uuid.UUID) error
	Overview(ctx context.Context, workspaceID uuid.UUID) (accounts.Overview, error)
	CreateSession(ctx context.Context, id, workspaceID uuid.UUID, tokenHash []byte, userAgent string, expires time.Time) error
	ResolveSession(ctx context.Context, tokenHash []byte, ttl time.Duration) (uuid.UUID, time.Time, bool, error)
	DeleteSession(ctx context.Context, tokenHash []byte) error
}

var _ Accounts = (*accounts.Repo)(nil)

type Enqueuer interface {
	Enqueue(ctx context.Context, kind string, workspaceID uuid.UUID, args any, uniqueKey string) (bool, error)
}

type Service struct {
	DB     *db.DB
	Repo   Accounts
	Tokens TokenStore
	Jobs   Enqueuer
	Now    func() time.Time
	// NewWB — фабричный метод клиента WB: в сервисе — wb.Factory.New, в тестах — подделка.
	NewWB func(token string, sandbox bool) WBClient
}

type WBClient interface {
	Ping(ctx context.Context, api wb.API) error
	SellerInfo(ctx context.Context) (wb.SellerInfo, error)
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

type LoginResult struct {
	WorkspaceID  uuid.UUID
	SessionToken string
	ExpiresAt    time.Time
}

// Login проверяет токен у WB, находит или создаёт пространство продавца,
// сохраняет токен в vault, открывает сессию и ставит импорт карточек.
func (s *Service) Login(ctx context.Context, raw, userAgent string) (LoginResult, error) {
	raw = strings.TrimSpace(raw)
	claims, client, err := s.verifyToken(ctx, raw)
	if err != nil {
		return LoginResult{}, err
	}
	sessionToken, hash, err := auth.NewToken()
	if err != nil {
		return LoginResult{}, err
	}
	a := loginAttempt{
		raw: raw, claims: claims, name: shopName(ctx, client), userAgent: truncate(userAgent, 300),
		info: tokenInfo(raw, claims), tokenHash: hash, expires: s.sessionExpiry(claims),
	}
	workspaceID, err := s.openWorkspace(ctx, a)
	if err != nil {
		return LoginResult{}, err
	}
	return LoginResult{WorkspaceID: workspaceID, SessionToken: sessionToken, ExpiresAt: a.expires}, nil
}

// loginAttempt — всё, что нужно транзакции входа.
type loginAttempt struct {
	raw, name, userAgent string
	claims               wb.Claims
	info                 tokens.WBTokenInfo
	tokenHash            []byte
	expires              time.Time
}

// verifyToken разбирает токен и проверяет его у WB: категории, ping обоих API.
func (s *Service) verifyToken(ctx context.Context, raw string) (wb.Claims, WBClient, error) {
	claims, err := wb.ParseToken(raw, s.now())
	switch {
	case errors.Is(err, wb.ErrTokenExpired):
		return wb.Claims{}, nil, ErrTokenExpired
	case err != nil:
		return wb.Claims{}, nil, ErrBadToken
	}
	if missing := claims.MissingFor(wb.ScopeContent, wb.ScopeFeedbacks); len(missing) > 0 {
		return wb.Claims{}, nil, &MissingScopesError{Missing: missing}
	}
	client := s.NewWB(raw, claims.Sandbox)
	pctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	for _, api := range []wb.API{wb.APIContent, wb.APIFeedbacks} {
		switch err := client.Ping(pctx, api); {
		case err == nil:
		case errors.Is(err, wb.ErrUnauthorized):
			return wb.Claims{}, nil, ErrTokenRejected
		case errors.Is(err, wb.ErrForbidden):
			return wb.Claims{}, nil, &MissingScopesError{Missing: []string{string(api)}}
		default:
			return wb.Claims{}, nil, fmt.Errorf("%w: %v", ErrWBUnavailable, err)
		}
	}
	return claims, client, nil
}

// shopName — название магазина из WB; не ответил за 3 с — «Мой магазин».
func shopName(ctx context.Context, client WBClient) string {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if info, err := client.SellerInfo(ctx); err == nil && info.DisplayName() != "" {
		return info.DisplayName()
	}
	return "Мой магазин"
}

func tokenInfo(raw string, c wb.Claims) tokens.WBTokenInfo {
	return tokens.WBTokenInfo{
		SellerID: c.SellerID, Last4: wb.Last4(raw), Scopes: c.Scopes(),
		ReadOnly: c.ReadOnly(), Sandbox: c.Sandbox, ExpiresAt: c.ExpiresAt,
	}
}

// sessionExpiry — сутки (auth.TTL), но не дольше срока токена WB.
func (s *Service) sessionExpiry(c wb.Claims) time.Time {
	expires := s.now().Add(auth.TTL)
	if c.ExpiresAt.Before(expires) {
		return c.ExpiresAt
	}
	return expires
}

// openWorkspace выполняет транзакцию входа; при гонке за slug с другим продавцом
// повторяет её со следующим кандидатом (до трёх раз).
func (s *Service) openWorkspace(ctx context.Context, a loginAttempt) (workspaceID uuid.UUID, err error) {
	for attempt := 0; ; attempt++ {
		err = s.DB.Do(ctx, func(ctx context.Context) error {
			workspaceID, err = s.openWorkspaceTx(ctx, a, attempt)
			return err
		})
		if !errors.Is(err, accounts.ErrSlugTaken) || attempt >= 3 {
			return workspaceID, err
		}
	}
}

// openWorkspaceTx — тело транзакции: пространство, токен, сессия, задача импорта.
func (s *Service) openWorkspaceTx(ctx context.Context, a loginAttempt, attempt int) (uuid.UUID, error) {
	conn, found, err := s.Repo.FindConnection(ctx, a.claims.Sandbox, a.claims.SellerID)
	if err != nil {
		return uuid.Nil, err
	}
	if !found {
		if conn, err = s.createWorkspace(ctx, a.name, a.claims, attempt); err != nil {
			return uuid.Nil, err
		}
		if err := s.Tokens.Put(ctx, conn.WorkspaceID, a.info, a.raw); err != nil {
			return uuid.Nil, err
		}
	} else if err := s.replaceToken(ctx, conn, a.info, a.claims, a.raw); err != nil {
		return uuid.Nil, err
	}
	sid, err := uuid.NewV7()
	if err != nil {
		return uuid.Nil, err
	}
	if err := s.Repo.CreateSession(ctx, sid, conn.WorkspaceID, a.tokenHash, a.userAgent, a.expires); err != nil {
		return uuid.Nil, err
	}
	task := tasks.ImportCards{ConnectionID: conn.ID}
	if _, err := s.Jobs.Enqueue(ctx, task.Kind(), conn.WorkspaceID, task, task.UniqueKey()); err != nil {
		return uuid.Nil, err
	}
	return conn.WorkspaceID, nil
}

// replaceToken: сохранённый токен заменяется, только если новый не беднее по категориям —
// вход «урезанным» токеном не должен ломать синхронизацию.
func (s *Service) replaceToken(ctx context.Context, conn accounts.Connection, info tokens.WBTokenInfo, claims wb.Claims, raw string) error {
	old, err := s.Tokens.Info(ctx, conn.WorkspaceID)
	if err != nil && !errors.Is(err, tokens.ErrNotFound) {
		return err
	}
	if err == nil && !coversScopes(claims.Scopes(), old.Scopes) {
		return nil
	}
	if err := s.Tokens.Put(ctx, conn.WorkspaceID, info, raw); err != nil {
		return err
	}
	return s.Repo.MarkConnectionActive(ctx, conn.ID)
}

func coversScopes(have, need []string) bool {
	set := make(map[string]bool, len(have))
	for _, h := range have {
		set[h] = true
	}
	for _, n := range need {
		if !set[n] {
			return false
		}
	}
	return true
}

func (s *Service) createWorkspace(ctx context.Context, name string, claims wb.Claims, attempt int) (accounts.Connection, error) {
	ids := make([]uuid.UUID, 5)
	for i := range ids {
		id, err := uuid.NewV7()
		if err != nil {
			return accounts.Connection{}, err
		}
		ids[i] = id
	}
	candidate, err := s.pickSlug(ctx, name, claims.SellerID, attempt)
	if err != nil {
		return accounts.Connection{}, err
	}
	err = s.Repo.CreateWorkspace(ctx, accounts.NewWorkspace{
		WorkspaceID: ids[0], ConnectionID: ids[1], SiteID: ids[2],
		Name: name, Sandbox: claims.Sandbox, SellerID: claims.SellerID, Slug: candidate,
		Pages: []accounts.NewPage{
			{ID: ids[3], Kind: "catalog", Path: "/", Title: name, Blocks: defaultCatalogBlocks},
			{ID: ids[4], Kind: "product", Path: "/p/:product", Title: "Товар", Blocks: defaultProductBlocks},
		},
	})
	return accounts.Connection{ID: ids[1], WorkspaceID: ids[0], Status: "active"}, err
}

// pickSlug — первый свободный кандидат из slug.Candidates; если заняты все — случайный shop-….
func (s *Service) pickSlug(ctx context.Context, name, sellerID string, attempt int) (string, error) {
	for c := range slug.Candidates(name, sellerID, attempt) {
		taken, err := s.Repo.SlugTaken(ctx, c)
		if err != nil {
			return "", err
		}
		if !taken {
			return c, nil
		}
	}
	return "shop-" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12], nil
}

// Страницы витрины по умолчанию (конфиг wbsite.page/1, без data).
var (
	defaultCatalogBlocks = mustJSON([]map[string]any{
		{"id": "header", "type": "header", "v": 1, "props": map[string]any{"showLogo": true, "sticky": true}},
		{"id": "grid", "type": "product_grid", "v": 1, "props": map[string]any{"source": map[string]any{"kind": "all_visible"}, "sort": "manual", "columns": 4, "limit": 100, "showRating": true}},
		{"id": "footer", "type": "footer", "v": 1, "props": map[string]any{"links": []any{}}},
	})
	defaultProductBlocks = mustJSON([]map[string]any{
		{"id": "header", "type": "header", "v": 1, "props": map[string]any{"showLogo": true, "sticky": true}},
		{"id": "gallery", "type": "product_gallery", "v": 1, "props": map[string]any{"layout": "top", "zoom": true}},
		{"id": "info", "type": "product_info", "v": 1, "props": map[string]any{"showBrand": true, "showVendorCode": false, "showRating": true}},
		{"id": "description", "type": "product_description", "v": 1, "props": map[string]any{"collapsed": false}},
		{"id": "specs", "type": "product_specs", "v": 1, "props": map[string]any{"limit": 20}},
		{"id": "reviews", "type": "reviews", "v": 1, "props": map[string]any{"limit": 5, "showAuthor": false, "layout": "list"}},
		{"id": "footer", "type": "footer", "v": 1, "props": map[string]any{"links": []any{}}},
	})
)

func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// DemoTTL — сколько живёт демо-сессия: на просмотр хватает, сессии не копятся.
const DemoTTL = 2 * time.Hour

// DemoLogin открывает сессию в демо-магазине (internal/demo) без токена WB: без vault
// и без импорта. Демо только для чтения — это решает demo.ReadOnly.
func (s *Service) DemoLogin(ctx context.Context, userAgent string) (LoginResult, error) {
	token, hash, err := auth.NewToken()
	if err != nil {
		return LoginResult{}, err
	}
	sid, err := uuid.NewV7()
	if err != nil {
		return LoginResult{}, err
	}
	expires := s.now().Add(DemoTTL)
	if err := s.Repo.CreateSession(ctx, sid, demo.WorkspaceID, hash, truncate(userAgent, 300), expires); err != nil {
		return LoginResult{}, err
	}
	return LoginResult{WorkspaceID: demo.WorkspaceID, SessionToken: token, ExpiresAt: expires}, nil
}

// Resolve — для auth.Middleware: пространство и конец живой сессии.
func (s *Service) Resolve(ctx context.Context, tokenHash []byte) (uuid.UUID, time.Time, bool, error) {
	return s.Repo.ResolveSession(ctx, tokenHash, auth.TTL)
}

func (s *Service) Logout(ctx context.Context, sessionToken string) error {
	return s.Repo.DeleteSession(ctx, auth.Hash(sessionToken))
}

// Me — пространство, статус токена и витрина для GET /v1/me.
type Me struct {
	WorkspaceID uuid.UUID
	ShopName    string
	Token       tokens.WBTokenInfo
	TokenStatus string // active | expiring | expired
	SiteSlug    string
	SiteStatus  string
	Demo        bool // демо-магазин: только просмотр
}

func (s *Service) Me(ctx context.Context, workspaceID uuid.UUID) (Me, error) {
	o, err := s.Repo.Overview(ctx, workspaceID)
	if err != nil {
		return Me{}, err
	}
	info, err := s.Tokens.Info(ctx, workspaceID)
	if err != nil && !errors.Is(err, tokens.ErrNotFound) {
		return Me{}, err
	}
	status := "active"
	switch left := info.ExpiresAt.Sub(s.now()); {
	case info.ExpiresAt.IsZero() || left <= 0:
		status = "expired"
	case left < 14*24*time.Hour:
		status = "expiring"
	}
	return Me{WorkspaceID: workspaceID, ShopName: o.Name, Token: info, TokenStatus: status,
		SiteSlug: o.SiteSlug, SiteStatus: o.SiteStatus, Demo: demo.Is(workspaceID)}, nil
}
