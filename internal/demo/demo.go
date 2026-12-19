// Package demo — демо-магазин «Demo» (витрина /s/demo): заполненный кабинет, в который
// можно войти без токена WB кнопкой «Посмотреть демо». Наполнение создаётся при старте API
// (Ensure), повторный старт ничего не дублирует. Демо только для чтения: смотреть и
// примерять в конструкторе можно, сохранять, публиковать и модерировать — нет, иначе
// любой посетитель менял бы общую публичную витрину.
package demo

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
)

// Slug — адрес демо-витрины; в slug зарезервирован, продавцу не достанется.
const Slug = "demo"

// SellerID — «продавец» демо-подключения (песочница): с настоящим sid WB не совпадёт.
const SellerID = "wbsite-demo"

var ns = uuid.MustParse("6f1d2c3e-6b0a-5d8e-9a51-0d3e5f7a9b10")

// id — постоянный id сущности демо: при каждом старте те же строки, а не новые.
func id(kind string, n int64) uuid.UUID {
	return uuid.NewSHA1(ns, []byte(kind+":"+strconv.FormatInt(n, 10)))
}

var (
	WorkspaceID  = id("workspace", 1)
	ConnectionID = id("connection", 1)
	SiteID       = id("site", 1)
)

// Is — это демо-пространство.
func Is(workspaceID uuid.UUID) bool { return workspaceID == WorkspaceID }

// ReadOnly отвечает 403 на запись в демо-пространстве. Пропускает чтение, превью
// страницы (ничего не сохраняет) и выход. Ставится после auth.Middleware.
func ReadOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, ok := auth.WorkspaceID(r.Context())
		if ok && Is(ws) && !allowed(r) {
			problem.Write(w, http.StatusForbidden, "Это демо-магазин: изменения не сохраняются",
				"Подключите свой магазин по токену WB — тогда можно сохранять, показывать отзывы и публиковать витрину.")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func allowed(r *http.Request) bool {
	switch {
	case r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions:
		return true
	case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/v1/site/pages/") && strings.HasSuffix(r.URL.Path, "/preview"):
		return true
	case r.Method == http.MethodDelete && r.URL.Path == "/v1/session":
		return true
	}
	return false
}
