// Package auth — сессия кабинета продавца: cookie, контекст запроса, middleware.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"time"

	"github.com/google/uuid"
)

const (
	CookieName = "__Host-wbsite_session"
	// TTL — сколько живёт сессия с момента входа. Запросы её не продлевают:
	// через сутки кабинет снова просит токен WB.
	TTL = 24 * time.Hour
)

type (
	ctxKey     struct{}
	expiresKey struct{}
)

// WorkspaceID — пространство продавца текущего запроса; ok=false — не вошёл.
func WorkspaceID(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(ctxKey{}).(uuid.UUID)
	return id, ok
}

// Expires — когда закончится сессия текущего запроса; нулевое время — не вошёл.
func Expires(ctx context.Context) time.Time {
	t, _ := ctx.Value(expiresKey{}).(time.Time)
	return t
}

func WithExpires(ctx context.Context, t time.Time) context.Context {
	return context.WithValue(ctx, expiresKey{}, t)
}

func WithWorkspace(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

// NewToken — случайный токен сессии для cookie и его SHA-256 для базы.
func NewToken() (token string, hash []byte, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return "", nil, err
	}
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, Hash(token), nil
}

func Hash(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

func SetCookie(w http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name: CookieName, Value: token, Path: "/", Expires: expires,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})
}

func ClearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: CookieName, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})
}

// Resolver находит пространство и конец сессии по хешу её токена; ok=false — сессии нет или она истекла.
type Resolver interface {
	Resolve(ctx context.Context, tokenHash []byte) (id uuid.UUID, expires time.Time, ok bool, err error)
}

// Middleware кладёт пространство продавца и конец сессии в контекст, если cookie действительна.
// Отказ (401) решает хендлер: вход и платформенные пути сессии не требуют.
func Middleware(res Resolver, onError func(context.Context, error)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie(CookieName)
			if err == nil && c.Value != "" {
				id, expires, ok, err := res.Resolve(r.Context(), Hash(c.Value))
				if err != nil {
					onError(r.Context(), err)
				} else if ok {
					r = r.WithContext(WithExpires(WithWorkspace(r.Context(), id), expires))
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireOrigin — защита от CSRF для изменяющих запросов: Origin должен быть из
// разрешённых (тот же список, что у CORS). Пустой Origin — не браузер, пропускаем.
func RequireOrigin(allowed func(origin string) bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
			default:
				if o := r.Header.Get("Origin"); o != "" && !allowed(o) {
					http.Error(w, "forbidden", http.StatusForbidden)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
