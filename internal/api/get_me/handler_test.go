package get_me

// Хендлер зависит от интерфейса Sessions, поэтому проверяется без базы.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/tokens"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/session"
)

type stubSessions struct {
	me  session.Me
	err error
}

func (s stubSessions) Me(context.Context, uuid.UUID) (session.Me, error) { return s.me, s.err }

func TestGetMe(t *testing.T) {
	ws := uuid.Must(uuid.NewV7())
	sessionEnds := time.Date(2026, 12, 20, 14, 0, 0, 0, time.UTC)
	call := func(s stubSessions, signedIn bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/v1/me", nil)
		if signedIn {
			r = r.WithContext(auth.WithExpires(auth.WithWorkspace(r.Context(), ws), sessionEnds))
		}
		w := httptest.NewRecorder()
		New(s, "https://wbsite.larek.tech").Handle(w, r)
		return w
	}

	if w := call(stubSessions{}, false); w.Code != http.StatusUnauthorized ||
		w.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("anonymous = %d %s", w.Code, w.Header().Get("Content-Type"))
	}
	// Причина сбоя уходит в лог, продавцу не показывается.
	w := call(stubSessions{err: errors.New("pq: connection refused")}, true)
	if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "pq:") {
		t.Fatalf("db error = %d %s", w.Code, w.Body)
	}

	const raw = "секретный-токен-продавца-1234"
	expires := time.Date(2027, 5, 13, 0, 0, 0, 0, time.UTC)
	me := session.Me{WorkspaceID: ws, ShopName: "Север", TokenStatus: "expiring", SiteSlug: "sever", SiteStatus: "published",
		Token: tokens.WBTokenInfo{SellerID: "seller-1", Last4: "1234", Scopes: []string{"content", "feedbacks"},
			ReadOnly: true, ExpiresAt: expires}}
	w = call(stubSessions{me: me}, true)
	var out struct {
		WorkspaceID string `json:"workspaceId"`
		ShopName    string `json:"shopName"`
		SessionEnds string `json:"sessionExpiresAt"`
		Token       struct {
			Last4     string   `json:"last4"`
			Scopes    []string `json:"scopes"`
			ReadOnly  bool     `json:"readOnly"`
			Status    string   `json:"status"`
			ExpiresAt string   `json:"expiresAt"`
		} `json:"token"`
		Site struct {
			Slug, Status string
			URL          string `json:"url"`
		} `json:"site"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || w.Code != http.StatusOK {
		t.Fatalf("code = %d, err = %v", w.Code, err)
	}
	if out.WorkspaceID != ws.String() || out.ShopName != "Север" || out.Token.Last4 != "1234" || len(out.Token.Scopes) != 2 ||
		!out.Token.ReadOnly || out.Token.Status != "expiring" || out.Token.ExpiresAt != "2027-05-13T00:00:00Z" || out.SessionEnds != "2026-12-20T14:00:00Z" ||
		out.Site.Slug != "sever" || out.Site.URL != "https://wbsite.larek.tech/s/sever" {
		t.Fatalf("me = %+v", out)
	}
	// НФТ-2: API не отдает ни токен, ни id продавца WB, только последние 4 символа.
	if body := w.Body.String(); strings.Contains(body, raw) || strings.Contains(body, "seller-1") {
		t.Fatalf("в ответе лишние данные токена: %s", body)
	}

	// У черновика адреса витрины нет, у токена без срока нет expiresAt.
	w = call(stubSessions{me: session.Me{SiteSlug: "sever", SiteStatus: "draft", TokenStatus: "expired"}}, true)
	if body := w.Body.String(); strings.Contains(body, `"url"`) || strings.Contains(body, `"expiresAt"`) {
		t.Fatalf("draft = %s", body)
	}
}
