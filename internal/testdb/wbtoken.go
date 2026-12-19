//go:build integration

package testdb

import (
	"encoding/base64"
	"encoding/json"
	"time"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/gateway/wb"
)

// WBToken — поддельный JWT WB с нужными категориями (подпись не проверяется). Живет 180 дней.
func WBToken(sellerID string, scopes ...wb.Scope) string {
	return WBTokenUntil(sellerID, time.Now().Add(180*24*time.Hour), scopes...)
}

// WBTokenUntil — то же с заданным сроком действия.
func WBTokenUntil(sellerID string, exp time.Time, scopes ...wb.Scope) string {
	var bits uint64
	for _, s := range scopes {
		bits |= 1 << uint(s)
	}
	payload, _ := json.Marshal(map[string]any{
		"id": "test", "sid": sellerID, "exp": exp.Unix(), "s": bits, "acc": 1,
	})
	enc := base64.RawURLEncoding.EncodeToString
	return enc([]byte(`{"alg":"ES256"}`)) + "." + enc(payload) + ".sig"
}
