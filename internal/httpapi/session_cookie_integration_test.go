//go:build integration

package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/gateway/wb"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/httpapi"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/accounts"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/jobs"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/testdb"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/session"
)

// Cookie ставится при входе на сутки, запросы её не переставляют;
// через сутки кабинет получает 401 и снова просит токен.
func TestSessionCookieLivesOneDay(t *testing.T) {
	pdb := testdb.Open(t)
	svc := &session.Service{DB: pdb, Repo: accounts.New(pdb), Tokens: testdb.NewTokens(), Jobs: jobs.New(pdb),
		NewWB: func(string, bool) session.WBClient { return okWB{} }}
	const admin = "https://wbsite-admin.larek.tech"
	srv := httptest.NewServer(httpapi.New(httpapi.Deps{Sessions: svc, AllowedOrigin: func(o string) bool { return o == admin }}))
	defer srv.Close()

	tok := testdb.WBToken("seller-1", wb.ScopeContent, wb.ScopeFeedbacks)
	req, _ := http.NewRequest("POST", srv.URL+"/v1/session", strings.NewReader(`{"token":"`+tok+`"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", admin)
	login, err := http.DefaultClient.Do(req)
	if err != nil || login.StatusCode != 200 {
		t.Fatalf("login = %v %v", login.StatusCode, err)
	}
	var cookie *http.Cookie
	for _, c := range login.Cookies() {
		if c.Name == auth.CookieName {
			cookie = c
		}
	}
	if cookie == nil {
		t.Fatal("вход не поставил cookie")
	}
	if left := time.Until(cookie.Expires); left < 23*time.Hour || left > 24*time.Hour {
		t.Fatalf("срок cookie через %v, нужно около суток", left)
	}
	me := func(want int) {
		t.Helper()
		req, _ := http.NewRequest("GET", srv.URL+"/v1/me", nil)
		req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: cookie.Value})
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		if set := r.Header.Get("Set-Cookie"); r.StatusCode != want || set != "" {
			t.Fatalf("me = %d, нужно %d; Set-Cookie = %q", r.StatusCode, want, set)
		}
	}

	me(http.StatusOK)
	if _, err := pdb.Pool.Exec(t.Context(), `UPDATE sessions
		SET created_at = created_at - interval '1 day', expires_at = expires_at - interval '1 day'`); err != nil {
		t.Fatal(err)
	}
	me(http.StatusUnauthorized)
}
