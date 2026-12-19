//go:build integration

package session_test

// Защитные тесты Login и Me перед рефакторингом: подбор slug, срок сессии,
// постановка импорта, статусы токена.

import (
	"context"
	"testing"
	"time"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/testdb"
)

func TestSlugCandidatesOrder(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService(t, fakeWB{name: "Север"})
	var got []string
	for _, seller := range []string{"seller-a", "seller-b", "seller-c", "zz-top-1"} {
		r, err := svc.Login(ctx, testdb.WBToken(seller, full...), "")
		if err != nil {
			t.Fatal(err)
		}
		me, _ := svc.Me(ctx, r.WorkspaceID)
		got = append(got, me.SiteSlug)
	}
	// название → название-<6 символов sid> → название-2 …
	want := []string{"sever", "sever-seller", "sever-2", "sever-zztop1"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("slugs = %v, want %v", got, want)
		}
	}
}

func TestSlugFallbacks(t *testing.T) {
	ctx := context.Background()
	for name, want := range map[string]string{
		"!!!":   "shop-abcdef", // из названия ничего не получилось
		"Admin": "shop-abcdef", // зарезервировано
		"":      "shop-abcdef", // SellerInfo без названия → «Мой магазин» → moy-magazin
	} {
		svc, _ := newService(t, fakeWB{name: name})
		r, err := svc.Login(ctx, testdb.WBToken("abc-def-123", full...), "")
		if err != nil {
			t.Fatal(err)
		}
		me, _ := svc.Me(ctx, r.WorkspaceID)
		if name == "" {
			want = "moy-magazin"
			if me.ShopName != "Мой магазин" {
				t.Fatalf("default name = %q", me.ShopName)
			}
		}
		if me.SiteSlug != want {
			t.Fatalf("%q: slug = %q, want %q", name, me.SiteSlug, want)
		}
	}
}

func TestLoginSideEffects(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService(t, fakeWB{name: "Север"})
	now := time.Now()
	svc.Now = func() time.Time { return now }
	r, err := svc.Login(ctx, testdb.WBToken("seller-1", full...), "agent/1.0")
	if err != nil {
		t.Fatal(err)
	}
	if d := r.ExpiresAt.Sub(now); d != auth.TTL {
		t.Fatalf("session ttl = %v", d)
	}
	var kind, args, ua string
	var jobsN, pages int
	_ = svc.DB.Pool.QueryRow(ctx, `SELECT count(*), max(kind), max(args::text) FROM jobs`).Scan(&jobsN, &kind, &args)
	if jobsN != 1 || kind != "import_cards" {
		t.Fatalf("jobs = %d %s", jobsN, kind)
	}
	_ = svc.DB.Pool.QueryRow(ctx, `SELECT user_agent FROM sessions`).Scan(&ua)
	_ = svc.DB.Pool.QueryRow(ctx, `SELECT count(*) FROM pages WHERE kind IN ('catalog', 'product')`).Scan(&pages)
	if ua != "agent/1.0" || pages != 2 {
		t.Fatalf("ua = %q, pages = %d", ua, pages)
	}
	// Повторный вход, пока импорт в очереди, вторую задачу не ставит.
	if _, err := svc.Login(ctx, testdb.WBToken("seller-1", full...), ""); err != nil {
		t.Fatal(err)
	}
	_ = svc.DB.Pool.QueryRow(ctx, `SELECT count(*) FROM jobs`).Scan(&jobsN)
	if jobsN != 1 {
		t.Fatalf("jobs after relogin = %d", jobsN)
	}
}

func TestMeTokenStatus(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService(t, fakeWB{name: "Север"})
	r, err := svc.Login(ctx, testdb.WBToken("seller-1", full...), "") // токен живёт 180 дней
	if err != nil {
		t.Fatal(err)
	}
	for shift, want := range map[time.Duration]string{
		0:                    "active",
		170 * 24 * time.Hour: "expiring",
		181 * 24 * time.Hour: "expired",
	} {
		svc.Now = func() time.Time { return time.Now().Add(shift) }
		me, err := svc.Me(ctx, r.WorkspaceID)
		if err != nil || me.TokenStatus != want {
			t.Fatalf("shift %v: %q %v", shift, me.TokenStatus, err)
		}
	}
}

// Сессия не должна жить дольше токена WB, даже если до его конца меньше суток.
func TestSessionDoesNotOutliveToken(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService(t, fakeWB{name: "Север"})
	tokenExp := time.Now().Add(12 * time.Hour).Truncate(time.Second)
	r, err := svc.Login(ctx, testdb.WBTokenUntil("seller-1", tokenExp, full...), "")
	if err != nil {
		t.Fatal(err)
	}
	if !r.ExpiresAt.Equal(tokenExp) {
		t.Fatalf("срок сессии при входе = %v, срок токена = %v", r.ExpiresAt, tokenExp)
	}
	if _, _, ok, err := svc.Resolve(ctx, auth.Hash(r.SessionToken)); err != nil || !ok {
		t.Fatalf("resolve = %v %v", ok, err)
	}
	var expires time.Time
	_ = svc.DB.Pool.QueryRow(ctx, `SELECT expires_at FROM sessions`).Scan(&expires)
	if !expires.Equal(tokenExp) {
		t.Fatalf("срок сессии в базе %v, токен истекает %v", expires.UTC(), tokenExp.UTC())
	}
}
