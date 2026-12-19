package create_session

// Защитные тесты: как ошибки входа превращаются в ответы API. Все случаи
// отказывают до обращения к базе, поэтому сервису база не нужна.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/gateway/wb"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/session"
)

type fakeWB struct{ pingErr map[wb.API]error }

func (f fakeWB) Ping(_ context.Context, api wb.API) error { return f.pingErr[api] }
func (fakeWB) SellerInfo(context.Context) (wb.SellerInfo, error) {
	return wb.SellerInfo{}, nil
}

func token(exp time.Time, scopes ...wb.Scope) string {
	var bits uint64
	for _, s := range scopes {
		bits |= 1 << uint(s)
	}
	p, _ := json.Marshal(map[string]any{"id": "t", "sid": "seller-1", "exp": exp.Unix(), "s": bits, "acc": 1})
	enc := base64.RawURLEncoding.EncodeToString
	return enc([]byte(`{"alg":"ES256"}`)) + "." + enc(p) + ".sig"
}

func TestLoginErrorResponses(t *testing.T) {
	future := time.Now().Add(24 * time.Hour)
	full := []wb.Scope{wb.ScopeContent, wb.ScopeFeedbacks}
	for _, tc := range []struct {
		name          string
		body          string
		ping          map[wb.API]error
		status        int
		title, detail string
	}{
		{name: "не JSON", body: `token=x`, status: 400, title: "Это не похоже на токен WB"},
		{name: "короткий", body: `{"token":"  abc  "}`, status: 400, title: "Это не похоже на токен WB"},
		{name: "не JWT", body: `{"token":"aaaaaaaaaaaaaaaaaaaaaaaaa"}`, status: 400, title: "Это не похоже на токен WB"},
		{name: "истёк", body: `{"token":"` + token(time.Now().Add(-time.Hour), full...) + `"}`, status: 422,
			title: "Срок действия токена истёк", detail: "Создайте новый токен в кабинете продавца WB и вставьте его сюда."},
		{name: "нет отзывов", body: `{"token":"` + token(future, wb.ScopeContent) + `"}`, status: 422,
			title: "Токену не хватает категорий", detail: "Создайте токен с категориями «Вопросы и отзывы»."},
		{name: "нет обеих", body: `{"token":"` + token(future, wb.ScopePrices) + `"}`, status: 422,
			title: "Токену не хватает категорий", detail: "Создайте токен с категориями «Контент» и «Вопросы и отзывы»."},
		{name: "WB отклонил", body: `{"token":"` + token(future, full...) + `"}`, ping: map[wb.API]error{wb.APIContent: wb.ErrUnauthorized},
			status: 422, title: "Wildberries не принял токен", detail: "Возможно, токен отозван. Создайте новый в кабинете продавца."},
		{name: "403 на отзывах", body: `{"token":"` + token(future, full...) + `"}`, ping: map[wb.API]error{wb.APIFeedbacks: wb.ErrForbidden},
			status: 422, title: "Токену не хватает категорий", detail: "Создайте токен с категориями «Вопросы и отзывы»."},
		{name: "403 на контенте", body: `{"token":"` + token(future, full...) + `"}`, ping: map[wb.API]error{wb.APIContent: wb.ErrForbidden},
			status: 422, title: "Токену не хватает категорий", detail: "Создайте токен с категориями «Контент»."},
		{name: "WB недоступен", body: `{"token":"` + token(future, full...) + `"}`, ping: map[wb.API]error{wb.APIContent: wb.ErrUnavailable},
			status: 502, title: "Wildberries не ответил на проверку токена", detail: "Попробуйте через пару минут."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := &session.Service{NewWB: func(string, bool) session.WBClient { return fakeWB{pingErr: tc.ping} }}
			w := httptest.NewRecorder()
			New(svc, "https://wbsite.larek.tech").Handle(w, httptest.NewRequest(http.MethodPost, "/v1/session", strings.NewReader(tc.body)))
			var p struct {
				Title  string `json:"title"`
				Status int    `json:"status"`
				Detail string `json:"detail"`
			}
			if err := json.NewDecoder(w.Body).Decode(&p); err != nil {
				t.Fatal(err)
			}
			if w.Code != tc.status || p.Status != tc.status || p.Title != tc.title || p.Detail != tc.detail {
				t.Fatalf("got %d %+v", w.Code, p)
			}
			if ct := w.Header().Get("Content-Type"); ct != "application/problem+json" {
				t.Fatalf("content-type = %q", ct)
			}
			if c := w.Header().Get("Set-Cookie"); c != "" {
				t.Fatalf("failed login must not set cookie: %q", c)
			}
		})
	}
}

type fakeSessions struct {
	err error
	me  session.Me
}

func (f fakeSessions) Login(context.Context, string, string) (session.LoginResult, error) {
	return session.LoginResult{SessionToken: "tok", ExpiresAt: time.Now().Add(time.Hour)}, f.err
}
func (f fakeSessions) DemoLogin(context.Context, string) (session.LoginResult, error) {
	return session.LoginResult{SessionToken: "demo-tok", ExpiresAt: time.Now().Add(time.Hour)}, f.err
}
func (f fakeSessions) Me(context.Context, uuid.UUID) (session.Me, error) { return f.me, nil }

// Вход в демо: cookie и ответ как у обычного входа, с demo=true; сбой — 503 без подробностей.
func TestDemoLogin(t *testing.T) {
	w := httptest.NewRecorder()
	New(fakeSessions{me: session.Me{ShopName: "Demo", SiteSlug: "demo", SiteStatus: "published", Demo: true}}, "https://wbsite.test").
		HandleDemo(w, httptest.NewRequest(http.MethodPost, "/v1/session/demo", nil))
	if w.Code != 200 || !strings.Contains(w.Header().Get("Set-Cookie"), "__Host-wbsite_session=demo-tok") ||
		!strings.Contains(w.Body.String(), `"demo":true`) || !strings.Contains(w.Body.String(), `"url":"https://wbsite.test/s/demo"`) {
		t.Fatalf("demo: %d %v %s", w.Code, w.Header(), w.Body)
	}
	w = httptest.NewRecorder()
	New(fakeSessions{err: errors.New("fk violation")}, "").HandleDemo(w, httptest.NewRequest(http.MethodPost, "/v1/session/demo", nil))
	if w.Code != 503 || strings.Contains(w.Body.String(), "fk") || w.Header().Get("Set-Cookie") != "" {
		t.Fatalf("demo down: %d %s", w.Code, w.Body)
	}
}

// Звено по умолчанию и успешный вход — через подставной сценарий (интерфейс Sessions).
func TestLoginUnexpectedErrorAndSuccess(t *testing.T) {
	body := `{"token":"` + token(time.Now().Add(time.Hour), wb.ScopeContent) + `"}`
	w := httptest.NewRecorder()
	New(fakeSessions{err: errors.New("db down")}, "").Handle(w, httptest.NewRequest(http.MethodPost, "/v1/session", strings.NewReader(body)))
	if w.Code != 500 || !strings.Contains(w.Body.String(), "Что-то пошло не так") || strings.Contains(w.Body.String(), "db down") {
		t.Fatalf("unexpected error: %d %s", w.Code, w.Body)
	}
	w = httptest.NewRecorder()
	New(fakeSessions{me: session.Me{ShopName: "Север", SiteSlug: "sever", SiteStatus: "draft"}}, "").
		Handle(w, httptest.NewRequest(http.MethodPost, "/v1/session", strings.NewReader(body)))
	if w.Code != 200 || !strings.Contains(w.Header().Get("Set-Cookie"), "__Host-wbsite_session=tok") || !strings.Contains(w.Body.String(), `"shopName":"Север"`) {
		t.Fatalf("success: %d %v %s", w.Code, w.Header(), w.Body)
	}
}
