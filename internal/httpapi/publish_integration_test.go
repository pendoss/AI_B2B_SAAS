//go:build integration

package httpapi_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// publish нажимает «Опубликовать» и ждёт, пока воркер выполнит задачу.
func (s seller) publish() map[string]any {
	s.a.t.Helper()
	code, ref := s.do("POST", "/v1/site/publish", "")
	if code != 202 {
		s.a.t.Fatalf("publish = %d %v", code, ref)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		_, job := s.do("GET", "/v1/jobs/"+ref["jobId"].(string), "")
		if job["status"] == "done" || job["status"] == "failed" {
			return job
		}
		time.Sleep(20 * time.Millisecond)
	}
	s.a.t.Fatal("публикация не закончилась за 5 секунд")
	return nil
}

func (s seller) versions() []any {
	s.a.t.Helper()
	_, v := s.do("GET", "/v1/site/versions", "")
	return v["items"].([]any)
}

// public — как витрина: без cookie и Origin.
func (a *app) public(path, etag string) (int, string, string) {
	a.t.Helper()
	req, _ := http.NewRequest("GET", a.srv.URL+path, nil)
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	resp, err := a.srv.Client().Do(req)
	if err != nil {
		a.t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get("ETag"), string(body)
}

// ФТ-7: публикация создаёт неизменяемую версию, повторная — следующую; откат без новой
// версии; черновик после публикации не меняет витрину; чужие задачи и версии — 404.
func TestPublishVersionsRestore(t *testing.T) {
	a := newApp(t)
	a.startWorker()
	s := a.login("seller-1", wbCard(101, "Куртка", "https://cdn/1.webp", "https://cdn/2.webp"), wbCard(102, "Шапка"), wbCard(103, "Шарф"))
	s.waitRuns(1)
	ids := s.productIDs()
	_, site := s.do("GET", "/v1/site", "")
	slug := site["slug"].(string)

	// Правила: без видимых товаров — 422, задача не ставится.
	code, problem := s.do("POST", "/v1/site/publish", "")
	if code != 422 || !strings.Contains(fmt.Sprint(problem["errors"]), "хотя бы у одного товара") {
		t.Fatalf("publish without products = %d %v", code, problem)
	}
	if code, _, _ := a.public("/public/v1/sites/"+slug, ""); code != 404 {
		t.Fatalf("черновик на витрине = %d", code)
	}

	s.do("POST", "/v1/products/bulk", fmt.Sprintf(`{"ids":[%q,%q],"visible":true}`, ids[101], ids[102]))
	if job := s.publish(); job["status"] != "done" || job["kind"] != "publish_site" {
		t.Fatalf("job = %v", job)
	}
	if v := s.versions(); len(v) != 1 || v[0].(map[string]any)["number"] != 1.0 || v[0].(map[string]any)["current"] != true || v[0].(map[string]any)["productsCount"] != 2.0 {
		t.Fatalf("versions = %v", v)
	}
	_, me := s.do("GET", "/v1/me", "")
	if st := me["site"].(map[string]any); st["status"] != "published" || st["url"] != "https://wbsite.larek.tech/s/"+slug {
		t.Fatalf("me.site = %v", st)
	}

	// Витрина: манифест без сессии, ETag и 304; только видимые товары; ничего лишнего.
	code, etag1, body1 := a.public("/public/v1/sites/"+slug, "")
	if code != 200 || etag1 == "" || !strings.Contains(body1, `"nmId": 101`) || strings.Contains(body1, `"nmId": 103`) {
		t.Fatalf("public = %d %s %s", code, etag1, body1)
	}
	_, me2 := s.do("GET", "/v1/me", "")
	for _, secret := range []string{me2["workspaceId"].(string), s.token, ids[101]} {
		if strings.Contains(body1, secret) {
			t.Fatalf("в манифесте лишнее: %q", secret)
		}
	}
	if code, _, body := a.public("/public/v1/sites/"+slug, etag1); code != 304 || body != "" {
		t.Fatalf("If-None-Match = %d %q", code, body)
	}
	code, _, doc := a.public("/public/v1/sites/"+slug+"/products/101", "")
	if code != 200 || !strings.Contains(doc, `"buy_on_wb"`) || !strings.Contains(doc, `"https://cdn/2.webp"`) {
		t.Fatalf("product doc = %d %s", code, doc)
	}
	if code, _, _ := a.public("/public/v1/sites/"+slug+"/products/103", ""); code != 404 {
		t.Fatalf("скрытый товар на витрине = %d", code)
	}

	// Черновик правится — витрина та же до следующей публикации.
	banner := `{"blocks":[{"id":"hero","type":"banner","v":1,"props":{"heading":"Зимняя распродажа"}},` +
		`{"id":"grid","type":"product_grid","v":1,"props":{"source":{"kind":"all_visible"}}}]}`
	if code, _ := s.do("PUT", "/v1/site/pages/"+s.pageID("catalog"), banner); code != 200 {
		t.Fatalf("save page = %d", code)
	}
	if _, etag, body := a.public("/public/v1/sites/"+slug, ""); etag != etag1 || strings.Contains(body, "Зимняя распродажа") {
		t.Fatal("черновик попал на витрину без публикации")
	}
	s.publish()
	_, etag2, body2 := a.public("/public/v1/sites/"+slug, "")
	if etag2 == etag1 || !strings.Contains(body2, "Зимняя распродажа") || len(s.versions()) != 2 {
		t.Fatalf("вторая публикация: %s %d", etag2, len(s.versions()))
	}

	// Версия неизменяема: UPDATE запрещён триггером.
	if _, err := a.pdb.Pool.Exec(context.Background(), `UPDATE site_versions SET manifest = '{}'`); err == nil {
		t.Fatal("UPDATE site_versions прошёл")
	}
	if _, err := a.pdb.Pool.Exec(context.Background(), `UPDATE site_version_products SET doc = '{}'`); err == nil {
		t.Fatal("UPDATE site_version_products прошёл")
	}

	// Откат: витрина снова на версии 1, новая версия не создаётся.
	if code, st := s.do("POST", "/v1/site/versions/1/restore", ""); code != 200 || st["status"] != "published" {
		t.Fatalf("restore = %d %v", code, st)
	}
	if _, etag, _ := a.public("/public/v1/sites/"+slug, ""); etag != etag1 {
		t.Fatalf("после отката etag = %s, want %s", etag, etag1)
	}
	if v := s.versions(); len(v) != 2 || v[1].(map[string]any)["current"] != true || v[0].(map[string]any)["current"] != false {
		t.Fatalf("versions after restore = %v", v)
	}
	if code, v := s.do("GET", "/v1/site/versions/2", ""); code != 200 || !strings.Contains(fmt.Sprint(v["manifest"]), "Зимняя распродажа") {
		t.Fatalf("version 2 = %d", code)
	}
	if code, _ := s.do("POST", "/v1/site/versions/9/restore", ""); code != 404 {
		t.Fatalf("restore missing = %d", code)
	}

	// Чужой продавец не видит задач и версий первого.
	other := a.login("seller-2", wbCard(201, "Панама"))
	other.waitRuns(1)
	_, ref := s.do("POST", "/v1/site/publish", "")
	for _, path := range []string{"/v1/jobs/" + ref["jobId"].(string), "/v1/site/versions/1"} {
		if code, _ := other.do("GET", path, ""); code != 404 {
			t.Errorf("чужое %s = %d", path, code)
		}
	}
	if code, _ := other.do("POST", "/v1/site/versions/1/restore", ""); code != 404 {
		t.Errorf("чужой откат = %d", code)
	}
	if len(other.versions()) != 0 {
		t.Error("второй продавец видит версии первого")
	}

	// Снять с публикации: витрина 404, версии на месте; повтор — 422; откат возвращает витрину.
	if code, st := s.do("POST", "/v1/site/unpublish", ""); code != 200 || st["status"] != "unpublished" || st["url"] != nil {
		t.Fatalf("unpublish = %d %v", code, st)
	}
	if code, _, _ := a.public("/public/v1/sites/"+slug, ""); code != 404 {
		t.Fatalf("снятая витрина = %d", code)
	}
	if code, _ := s.do("POST", "/v1/site/unpublish", ""); code != 422 {
		t.Fatalf("повторное снятие = %d", code)
	}
	if code, _ := s.do("POST", "/v1/site/versions/2/restore", ""); code != 200 {
		t.Fatalf("restore after unpublish = %d", code)
	}
	if code, _, _ := a.public("/public/v1/sites/"+slug, ""); code != 200 {
		t.Fatalf("витрина после отката = %d", code)
	}

	// Публичные ручки — только GET и без сессии; кабинетные без сессии — 401.
	anon := seller{a: a, c: a.srv.Client()}
	for _, c := range []struct{ method, path string }{{"POST", "/v1/site/publish"}, {"GET", "/v1/site/versions"}, {"POST", "/v1/site/unpublish"}} {
		if code, _ := anon.do(c.method, c.path, ""); code != 401 {
			t.Errorf("%s %s без сессии = %d", c.method, c.path, code)
		}
	}
	if code, _ := anon.do("POST", "/public/v1/sites/"+slug, ""); code != 405 {
		t.Errorf("POST на публичную ручку = %d", code)
	}
}

// Цвет магазина: только из готовых, виден в кабинете сразу, на витрине — после публикации.
func TestShopAccent(t *testing.T) {
	a := newApp(t)
	a.startWorker()
	s := a.login("seller-1", wbCard(101, "Куртка"))
	s.waitRuns(1)
	if code, _ := s.do("PATCH", "/v1/site", `{"theme":{"accent":"red"}}`); code != 400 {
		t.Fatalf("не #rrggbb = %d", code) // любой #rrggbb подходит (ПР #70), прочее — нет
	}
	code, site := s.do("PATCH", "/v1/site", `{"theme":{"accent":"#047857"}}`)
	if code != 200 || site["theme"].(map[string]any)["accent"] != "#047857" {
		t.Fatalf("цвет = %d %v", code, site)
	}
	if _, got := s.do("GET", "/v1/site", ""); got["theme"].(map[string]any)["accent"] != "#047857" {
		t.Fatalf("GET /v1/site = %v", got["theme"])
	}
	s.do("POST", "/v1/products/bulk", `{"all":true,"visible":true}`)
	s.publish()
	if m := storefront(t, a, site["slug"].(string)); m["theme"].(map[string]any)["accent"] != "#047857" {
		t.Fatalf("тема в манифесте = %v", m["theme"])
	}
	other := a.login("seller-2", wbCard(201, "Панама"))
	other.waitRuns(1)
	if _, got := other.do("GET", "/v1/site", ""); got["theme"] != nil && got["theme"].(map[string]any)["accent"] != nil {
		t.Fatalf("цвет продавца 1 у продавца 2: %v", got["theme"])
	}
}
