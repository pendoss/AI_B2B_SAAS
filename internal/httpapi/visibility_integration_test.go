//go:build integration

package httpapi_test

import (
	"fmt"
	"testing"
	"time"
)

// productIDs — id товаров продавца по nmID.
func (s seller) productIDs() map[int64]string {
	s.a.t.Helper()
	_, list := s.do("GET", "/v1/products?limit=200", "")
	out := map[int64]string{}
	for _, it := range list["items"].([]any) {
		it := it.(map[string]any)
		out[int64(it["nmId"].(float64))] = it["id"].(string)
	}
	return out
}

// waitRuns ждёт, пока импортов станет n и последний закончится.
func (s seller) waitRuns(n int) map[string]any {
	s.a.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		_, body := s.do("GET", "/v1/sync/runs", "")
		if items := body["items"].([]any); len(items) >= n {
			if run := items[0].(map[string]any); run["status"] != "running" {
				return run
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	s.a.t.Fatalf("импорт №%d не закончился за 5 секунд", n)
	return nil
}

func (s seller) visible(id string) bool {
	s.a.t.Helper()
	code, p := s.do("GET", "/v1/products/"+id, "")
	if code != 200 {
		s.a.t.Fatalf("GET товара = %d", code)
	}
	return p["visible"].(bool)
}

// ФТ-6: продавец отмечает товары для витрины; отметки переживают повторный импорт,
// архивный товар показать нельзя, чужой товар не виден и не меняется.
func TestProductVisibility(t *testing.T) {
	a := newApp(t)
	a.startWorker()
	s := a.login("seller-1", wbCard(101, "Куртка", "https://cdn/1.webp"), wbCard(102, "Шапка"), wbCard(103, "Шарф"))
	s.waitRuns(1)
	ids := s.productIDs()

	// Нет строки в product_overrides — товар скрыт.
	for nm, id := range ids {
		if s.visible(id) {
			t.Fatalf("товар %d виден до отметки", nm)
		}
	}

	code, p := s.do("PATCH", "/v1/products/"+ids[101], `{"visible":true}`)
	if code != 200 || p["visible"] != true || p["nmId"] != 101.0 {
		t.Fatalf("показать = %d %v", code, p)
	}
	if code, p := s.do("PATCH", "/v1/products/"+ids[101], `{"visible":true}`); code != 200 || p["visible"] != true {
		t.Fatalf("повтор = %d %v", code, p) // идемпотентно
	}

	// «Показать все»: меняются только скрытые; повтор ничего не меняет.
	if code, r := s.do("POST", "/v1/products/bulk", `{"all":true,"visible":true}`); code != 200 || r["changed"] != 2.0 {
		t.Fatalf("показать все = %d %v", code, r)
	}
	if _, r := s.do("POST", "/v1/products/bulk", `{"all":true,"visible":true}`); r["changed"] != 0.0 {
		t.Fatalf("повтор «показать все» = %v", r)
	}
	if _, r := s.do("POST", "/v1/products/bulk", fmt.Sprintf(`{"ids":[%q],"visible":false}`, ids[103])); r["changed"] != 1.0 {
		t.Fatalf("скрыть один = %v", r)
	}

	// Повторный импорт: куртка изменилась на WB, шапка пропала (архив), шарф без изменений.
	// Повторный вход ставит новый импорт.
	s = a.login("seller-1", wbCard(101, "Куртка зимняя", "https://cdn/1.webp"), wbCard(103, "Шарф"))
	if run := s.waitRuns(2); run["status"] != "done" || run["archived"] != 1.0 {
		t.Fatalf("повторный импорт = %v", run)
	}
	_, jacket := s.do("GET", "/v1/products/"+ids[101], "")
	if jacket["title"] != "Куртка зимняя" || jacket["visible"] != true {
		t.Fatalf("импорт сбросил отметку: %v", jacket)
	}
	if s.visible(ids[103]) {
		t.Fatal("скрытый шарф стал видимым после импорта")
	}

	// Архивную шапку не показать; скрыть можно.
	code, p = s.do("PATCH", "/v1/products/"+ids[102], `{"visible":true}`)
	if code != 422 || p["title"] != "Товар в архиве" {
		t.Fatalf("показать архивный = %d %v", code, p)
	}
	if code, p := s.do("PATCH", "/v1/products/"+ids[102], `{"visible":false}`); code != 200 || p["visible"] != false {
		t.Fatalf("скрыть архивный = %d %v", code, p)
	}
	// «Показать все» архивную тоже пропускает.
	if _, r := s.do("POST", "/v1/products/bulk", `{"all":true,"visible":true}`); r["changed"] != 1.0 || s.visible(ids[102]) {
		t.Fatalf("показать все с архивным = %v", r)
	}

	// Чужой продавец: 404 на товар, массовая правка чужие id пропускает.
	other := a.login("seller-2", wbCard(201, "Панама"))
	other.waitRuns(1)
	if code, _ := other.do("PATCH", "/v1/products/"+ids[101], `{"visible":false}`); code != 404 {
		t.Fatalf("чужой товар = %d", code)
	}
	if _, r := other.do("POST", "/v1/products/bulk", fmt.Sprintf(`{"ids":[%q],"visible":false}`, ids[101])); r["changed"] != 0.0 {
		t.Fatalf("чужие id в bulk = %v", r)
	}
	if _, r := other.do("POST", "/v1/products/bulk", `{"all":true,"visible":false}`); r["changed"] != 0.0 {
		t.Fatalf("«скрыть все» у второго продавца = %v", r)
	}
	if !s.visible(ids[101]) {
		t.Fatal("второй продавец изменил чужой товар")
	}

	// Без сессии — 401.
	anon := seller{a: a, c: a.srv.Client()}
	if code, _ := anon.do("PATCH", "/v1/products/"+ids[101], `{"visible":false}`); code != 401 {
		t.Fatalf("PATCH без сессии = %d", code)
	}
	if code, _ := anon.do("POST", "/v1/products/bulk", `{"all":true,"visible":false}`); code != 401 {
		t.Fatalf("bulk без сессии = %d", code)
	}
}
