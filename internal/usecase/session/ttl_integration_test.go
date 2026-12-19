//go:build integration

package session_test

// Сессия живёт сутки с момента входа: запросы её не продлевают, а сессии,
// записанные прежним кодом на месяц вперёд, заканчиваются по тому же правилу.

import (
	"context"
	"testing"
	"time"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/testdb"
)

func TestSessionLivesOneDay(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		name, age, left string        // сколько назад вошли и сколько осталось до expires_at
		want            time.Duration // сколько ещё проживёт сессия; 0 — закончилась
	}{
		{"вошли 23 часа назад", "23 hours", "1 hour", time.Hour},
		{"срок истёк", "24 hours 1 minute", "-1 minute", 0},
		{"прежний код продлил на месяц, вошли сегодня", "23 hours", "30 days", time.Hour},
		{"прежний код продлил на месяц, вошли давно", "25 hours", "30 days", 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			svc, _ := newService(t, fakeWB{name: "Север"})
			r, err := svc.Login(ctx, testdb.WBToken("seller-1", full...), "") // токен живёт 180 дней
			if err != nil {
				t.Fatal(err)
			}
			if _, err := svc.DB.Pool.Exec(ctx, `UPDATE sessions SET max_expires_at = NULL,
				created_at = now() - $1::text::interval, expires_at = now() + $2::text::interval`, c.age, c.left); err != nil {
				t.Fatal(err)
			}
			const row = `SELECT xmin::text FROM sessions`
			var before, after string // xmin меняется при каждой записи строки
			if err := svc.DB.Pool.QueryRow(ctx, row).Scan(&before); err != nil {
				t.Fatal(err)
			}
			ws, until, ok, err := svc.Resolve(ctx, auth.Hash(r.SessionToken))
			if err != nil || ok != (c.want > 0) || (ok && ws != r.WorkspaceID) {
				t.Fatalf("resolve = %v %v %v, нужно ещё %v", ws, ok, err, c.want)
			}
			if d := time.Until(until) - c.want; ok && d.Abs() > time.Minute {
				t.Fatalf("сессия до %v, нужно ещё %v", until, c.want)
			}
			if err := svc.DB.Pool.QueryRow(ctx, row).Scan(&after); err != nil {
				t.Fatal(err)
			}
			if after != before {
				t.Fatal("проверка сессии не должна её менять")
			}
		})
	}
}
