//go:build wblive

// Живая проверка на токене своего магазина:
//
//	set -a; . ./.env.override; set +a
//	go test -tags wblive -run TestLive -v ./internal/gateway/wb/
//
// Печатает только счётчики и имена полей — без названий товаров и ссылок.
package wb

import (
	"context"
	"encoding/json"
	"os"
	"sort"
	"testing"
	"time"
)

func TestLive(t *testing.T) {
	tok := os.Getenv("WB_DEV_TOKEN")
	if tok == "" {
		t.Skip("WB_DEV_TOKEN не задан")
	}
	claims, err := ParseToken(tok, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("токен: sandbox=%v kind=%d readOnly=%v scopes=%v истекает=%s",
		claims.Sandbox, claims.Kind, claims.ReadOnly(), claims.Scopes(), claims.ExpiresAt.Format("2006-01-02"))

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	c := NewClient(nil, tok, claims.Sandbox)
	for _, api := range []API{APIContent, APIFeedbacks} {
		if err := c.Ping(ctx, api); err != nil {
			t.Fatalf("ping %s: %v", api, err)
		}
	}
	if info, err := c.SellerInfo(ctx); err != nil {
		t.Logf("seller-info: %v", err)
	} else {
		t.Logf("seller-info: name задан=%v tradeMark задан=%v", info.Name != "", info.TradeMark != "")
	}

	page, err := c.ListCards(ctx, CardsCursor{})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("карточек на первой странице: %d, последняя страница: %v", len(page.Cards), page.Done)

	var raw struct {
		Cards []struct {
			Photos []map[string]any `json:"photos"`
		} `json:"cards"`
	}
	_ = json.Unmarshal(page.Raw, &raw)
	keys := map[string]bool{}
	withPhoto, best := 0, 0
	for i, card := range raw.Cards {
		if len(card.Photos) > 0 {
			withPhoto++
		}
		for _, p := range card.Photos {
			for k := range p {
				keys[k] = true
			}
		}
		for _, p := range page.Cards[i].Photos {
			if p.Best() != "" {
				best++
			}
		}
	}
	names := make([]string, 0, len(keys))
	for k := range keys {
		names = append(names, k)
	}
	sort.Strings(names)
	t.Logf("карточек с фото: %d; поля фото в ответе WB: %v; фото, у которых Best() нашёл ссылку: %d", withPhoto, names, best)
}
