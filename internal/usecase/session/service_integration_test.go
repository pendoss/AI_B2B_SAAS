//go:build integration

package session_test

import (
	"context"
	"errors"
	"testing"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/gateway/wb"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/accounts"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/jobs"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/testdb"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/session"
)

type fakeWB struct {
	pingErr error
	name    string
}

func (f fakeWB) Ping(context.Context, wb.API) error { return f.pingErr }
func (f fakeWB) SellerInfo(context.Context) (wb.SellerInfo, error) {
	return wb.SellerInfo{TradeMark: f.name}, nil
}

func newService(t *testing.T, w fakeWB) (*session.Service, *testdb.Tokens) {
	pdb := testdb.Open(t)
	toks := testdb.NewTokens()
	return &session.Service{
		DB: pdb, Repo: accounts.New(pdb), Tokens: toks, Jobs: jobs.New(pdb),
		NewWB: func(string, bool) session.WBClient { return w },
	}, toks
}

var full = []wb.Scope{wb.ScopeContent, wb.ScopeFeedbacks, wb.ScopeReadOnly}

func TestLoginCreatesWorkspaceAndReusesIt(t *testing.T) {
	ctx := context.Background()
	svc, toks := newService(t, fakeWB{name: "Север"})
	tok := testdb.WBToken("seller-1", full...)

	r1, err := svc.Login(ctx, tok, "test")
	if err != nil {
		t.Fatal(err)
	}
	me, err := svc.Me(ctx, r1.WorkspaceID)
	if err != nil {
		t.Fatal(err)
	}
	if me.ShopName != "Север" || me.SiteSlug != "sever" || me.SiteStatus != "draft" || me.TokenStatus != "active" {
		t.Fatalf("me = %+v", me)
	}
	if toks.Raw[r1.WorkspaceID] != tok {
		t.Fatal("token not stored")
	}
	ws, _, ok, err := svc.Resolve(ctx, auth.Hash(r1.SessionToken))
	if err != nil || !ok || ws != r1.WorkspaceID {
		t.Fatalf("resolve = %v %v %v", ws, ok, err)
	}

	r2, err := svc.Login(ctx, tok, "test")
	if err != nil {
		t.Fatal(err)
	}
	if r2.WorkspaceID != r1.WorkspaceID || r2.SessionToken == r1.SessionToken {
		t.Fatal("second login must reuse workspace and open a new session")
	}
	var queued int
	if err := svc.DB.Pool.QueryRow(ctx, `SELECT count(*) FROM jobs WHERE status = 'queued'`).Scan(&queued); err != nil {
		t.Fatal(err)
	}
	if queued != 1 {
		t.Fatalf("queued jobs = %d, want 1 (unique per connection)", queued)
	}
	var pages int
	_ = svc.DB.Pool.QueryRow(ctx, `SELECT count(*) FROM pages`).Scan(&pages)
	if pages != 2 {
		t.Fatalf("pages = %d", pages)
	}

	if err := svc.Logout(ctx, r1.SessionToken); err != nil {
		t.Fatal(err)
	}
	if _, _, ok, _ := svc.Resolve(ctx, auth.Hash(r1.SessionToken)); ok {
		t.Fatal("session must be gone after logout")
	}
}

func TestLoginSlugCollisionAndSandboxSeparation(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService(t, fakeWB{name: "Север"})
	a, err := svc.Login(ctx, testdb.WBToken("seller-a", full...), "")
	if err != nil {
		t.Fatal(err)
	}
	b, err := svc.Login(ctx, testdb.WBToken("seller-b", full...), "")
	if err != nil {
		t.Fatal(err)
	}
	ma, _ := svc.Me(ctx, a.WorkspaceID)
	mb, _ := svc.Me(ctx, b.WorkspaceID)
	if ma.SiteSlug == mb.SiteSlug || mb.SiteSlug != "sever-seller" {
		t.Fatalf("slugs %q %q", ma.SiteSlug, mb.SiteSlug)
	}
}

func TestLoginErrors(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService(t, fakeWB{})
	if _, err := svc.Login(ctx, "garbage", ""); !errors.Is(err, session.ErrBadToken) {
		t.Fatalf("garbage: %v", err)
	}
	var missing *session.MissingScopesError
	if _, err := svc.Login(ctx, testdb.WBToken("s", wb.ScopeContent), ""); !errors.As(err, &missing) || missing.Missing[0] != "feedbacks" {
		t.Fatalf("missing scopes: %v", err)
	}
	svc.NewWB = func(string, bool) session.WBClient { return fakeWB{pingErr: wb.ErrUnauthorized} }
	if _, err := svc.Login(ctx, testdb.WBToken("s", full...), ""); !errors.Is(err, session.ErrTokenRejected) {
		t.Fatalf("rejected: %v", err)
	}
	svc.NewWB = func(string, bool) session.WBClient { return fakeWB{pingErr: wb.ErrUnavailable} }
	if _, err := svc.Login(ctx, testdb.WBToken("s", full...), ""); !errors.Is(err, session.ErrWBUnavailable) {
		t.Fatalf("unavailable: %v", err)
	}
	var n int
	_ = svc.DB.Pool.QueryRow(ctx, `SELECT count(*) FROM workspaces`).Scan(&n)
	if n != 0 {
		t.Fatal("failed logins must not create workspaces")
	}
}

func TestPoorerTokenDoesNotReplaceStored(t *testing.T) {
	ctx := context.Background()
	svc, toks := newService(t, fakeWB{name: "Север"})
	rich := testdb.WBToken("seller-1", wb.ScopeContent, wb.ScopeFeedbacks, wb.ScopePrices)
	r, err := svc.Login(ctx, rich, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Login(ctx, testdb.WBToken("seller-1", full...), ""); err != nil {
		t.Fatal(err)
	}
	if toks.Raw[r.WorkspaceID] != rich {
		t.Fatal("poorer token replaced the stored one")
	}
}
