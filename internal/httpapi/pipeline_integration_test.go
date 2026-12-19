//go:build integration

package httpapi_test

// Сквозные сценарии на настоящем Postgres: HTTP API, очередь задач, воркер и импорт
// работают вместе. Подменен только Wildberries.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"git.k.larek.tech/larek-tech/platform/go/db"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/gateway/wb"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/httpapi"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/accounts"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/jobs"
	mediarepo "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/media"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/overrides"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/publishing"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/sites"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/tasks"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/testdb"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/importer"
	mediasvc "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/media"
	productsvc "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/products"
	pubsvc "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/publishing"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/session"
	sitesvc "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/sites"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/worker"
)

const adminOrigin = "https://wbsite-admin.larek.tech"

// fakeCards — выдача карточек WB по продавцу: страницы по 2 карточки.
type fakeCards struct {
	cards []wb.Card
	err   error
}

func (f fakeCards) ListCards(_ context.Context, after wb.CardsCursor) (wb.CardsPage, error) {
	if f.err != nil {
		return wb.CardsPage{}, f.err
	}
	from := int(after.NmID)
	to := min(from+2, len(f.cards))
	return wb.CardsPage{Cards: f.cards[from:to], Next: wb.CardsCursor{NmID: int64(to)}, Done: to == len(f.cards)}, nil
}

// app — API и воркер на одной базе, как в бою: cmd/api и cmd/worker/jobs.
type app struct {
	t      *testing.T
	pdb    *db.DB
	srv    *httptest.Server
	toks   *testdb.Tokens
	runner *worker.Runner
	// wbCards — что WB отдаст по токену продавца.
	wbCards map[string]fakeCards
}

func newApp(t *testing.T) *app {
	t.Helper()
	pdb := testdb.Open(t)
	a := &app{t: t, pdb: pdb, toks: testdb.NewTokens(), wbCards: map[string]fakeCards{}}
	svc := &session.Service{DB: pdb, Repo: accounts.New(pdb), Tokens: a.toks, Jobs: jobs.New(pdb),
		NewWB: func(string, bool) session.WBClient { return okWB{} }}
	a.srv = httptest.NewTLSServer(httpapi.New(httpapi.Deps{
		Sessions: svc, Catalog: catalog.New(pdb),
		Products: &productsvc.Service{Overrides: overrides.New(pdb), Catalog: catalog.New(pdb)}, Sites: &sitesvc.Service{Repo: sites.New(pdb)},
		Publishing: &pubsvc.Service{Tx: pdb, Repo: publishing.New(pdb), Jobs: jobs.New(pdb)}, Jobs: jobs.New(pdb), Media: &mediasvc.Service{Repo: mediarepo.New(pdb), Store: newMemStore()},
		StorefrontBase: "https://wbsite.larek.tech",
		AllowedOrigin:  func(o string) bool { return o == adminOrigin },
	}))
	t.Cleanup(a.srv.Close)

	imp := &importer.Importer{DB: pdb, Catalog: catalog.New(pdb), Tokens: a.toks,
		NewWB: func(token string, _ bool) importer.CardLister { return a.wbCards[token] }}
	pub := &pubsvc.Service{Tx: pdb, Repo: publishing.New(pdb), Jobs: jobs.New(pdb)}
	a.runner = &worker.Runner{
		DB: pdb, Jobs: jobs.New(pdb), ID: "test-worker", Poll: 50 * time.Millisecond,
		IsPermanent: func(err error) bool {
			return errors.Is(err, importer.ErrPermanent) || errors.Is(err, pubsvc.ErrPermanent)
		},
		OnFailed: func(ctx context.Context, j jobs.Job, _ error) { _ = imp.Abandon(ctx, j.ID) },
		Handlers: worker.Handlers(
			worker.On(func(ctx context.Context, j jobs.Job, task tasks.ImportCards) error {
				return imp.ImportCards(ctx, j.ID, j.WorkspaceID, task.ConnectionID)
			}),
			worker.On(func(ctx context.Context, j jobs.Job, task tasks.PublishSite) error {
				_, err := pub.Publish(ctx, j.WorkspaceID, task.SiteID)
				return err
			}),
		),
	}
	return a
}

// startWorker запускает раннер и останавливает его в конце теста.
func (a *app) startWorker() {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- a.runner.Run(ctx) }()
	a.t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				a.t.Errorf("worker: %v", err)
			}
		case <-time.After(5 * time.Second):
			a.t.Error("воркер не остановился по отмене контекста")
		}
	})
}

// seller — браузер одного продавца: своя cookie.
type seller struct {
	a     *app
	c     *http.Client
	token string
}

func (a *app) login(sellerID string, cards ...wb.Card) seller {
	a.t.Helper()
	s := seller{a: a, c: a.srv.Client(), token: testdb.WBToken(sellerID, wb.ScopeContent, wb.ScopeFeedbacks)}
	cp := *s.c
	cp.Jar, _ = cookiejar.New(nil)
	s.c = &cp
	a.wbCards[s.token] = fakeCards{cards: cards}
	if code, body := s.do("POST", "/v1/session", `{"token":"`+s.token+`"}`); code != 200 {
		a.t.Fatalf("login %s = %d %v", sellerID, code, body)
	}
	return s
}

func (s seller) do(method, path, body string) (int, map[string]any) {
	s.a.t.Helper()
	req, _ := http.NewRequest(method, s.a.srv.URL+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if method != http.MethodGet {
		req.Header.Set("Origin", adminOrigin)
	}
	resp, err := s.c.Do(req)
	if err != nil {
		s.a.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

// waitRun опрашивает /v1/sync/runs, как админка, пока последний импорт не закончится.
func (s seller) waitRun() map[string]any {
	s.a.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		code, body := s.do("GET", "/v1/sync/runs", "")
		if code != 200 {
			s.a.t.Fatalf("runs = %d", code)
		}
		if items := body["items"].([]any); len(items) > 0 {
			if run := items[0].(map[string]any); run["status"] != "running" {
				return run
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	s.a.t.Fatal("импорт не закончился за 5 секунд")
	return nil
}

func (s seller) pageID(kind string) string {
	s.a.t.Helper()
	_, site := s.do("GET", "/v1/site", "")
	for _, p := range site["pages"].([]any) {
		if p := p.(map[string]any); p["kind"] == kind {
			return p["id"].(string)
		}
	}
	s.a.t.Fatalf("нет страницы %s", kind)
	return ""
}

func wbCard(nm int64, title string, photos ...string) wb.Card {
	c := wb.Card{NmID: nm, ImtID: nm, Title: title, Brand: "Север", VendorCode: fmt.Sprintf("A-%d", nm)}
	for _, u := range photos {
		c.Photos = append(c.Photos, wb.Photo{Big: u})
	}
	return c
}

func gridWith(nmIDs ...int64) string {
	ids, _ := json.Marshal(nmIDs)
	return `{"blocks":[{"id":"grid","type":"product_grid","v":1,"props":{"source":{"kind":"manual","nmIds":` + string(ids) + `}}}]}`
}

// Главный сценарий продукта целиком: продавец входит по токену, воркер импортирует
// карточки, продавец отмечает товары, собирает главную, публикует, витрина отдаёт
// опубликованное; вторая публикация и откат; второй продавец изолирован.
func TestLoginImportProducts(t *testing.T) {
	a := newApp(t)
	s := a.login("seller-1",
		wbCard(101, "Куртка", "https://cdn/1.webp", "https://cdn/2.webp"), wbCard(102, "Шапка"), wbCard(103, "Шарф"))

	// Воркер еще не запущен: задача в очереди, товаров нет.
	if code, list := s.do("GET", "/v1/products?limit=10", ""); code != 200 || list["total"] != 0.0 {
		t.Fatalf("products before import = %d %v", code, list)
	}
	var queued int
	_ = a.pdb.Pool.QueryRow(context.Background(), `SELECT count(*) FROM jobs WHERE kind = 'import_cards' AND status = 'queued'`).Scan(&queued)
	if queued != 1 {
		t.Fatalf("задач импорта в очереди: %d", queued)
	}

	a.startWorker()
	run := s.waitRun()
	if run["status"] != "done" || run["kind"] != "cards" || run["added"] != 3.0 || run["failed"] != 0.0 || run["finishedAt"] == nil {
		t.Fatalf("run = %v", run)
	}

	code, list := s.do("GET", "/v1/products?limit=10", "")
	items := list["items"].([]any)
	if code != 200 || list["total"] != 3.0 || len(items) != 3 {
		t.Fatalf("products = %d %v", code, list)
	}
	// Новые товары скрыты с витрины, пока продавец их не включит (К-5).
	last := items[2].(map[string]any)
	if last["nmId"] != 101.0 || last["title"] != "Куртка" || last["visible"] != false || last["photosCount"] != 2.0 {
		t.Fatalf("product = %v", last)
	}
	code, card := s.do("GET", "/v1/products/"+last["id"].(string), "")
	if code != 200 || card["title"] != "Куртка" || len(card["photos"].([]any)) != 2 {
		t.Fatalf("card = %d %v", code, card)
	}
	// Поиск по артикулу продавца.
	if _, found := s.do("GET", "/v1/products?limit=10&q=A-102", ""); found["total"] != 1.0 {
		t.Fatalf("search = %v", found)
	}

	var jobStatus string
	_ = a.pdb.Pool.QueryRow(context.Background(), `SELECT status FROM jobs`).Scan(&jobStatus)
	if jobStatus != "done" {
		t.Fatalf("job = %s", jobStatus)
	}

	// Дальше — путь до витрины: отметить товары → собрать страницу → опубликовать →
	// витрина отдаёт блоки и товары → правка → версия №2 → откат → снова №1.
	ids := s.productIDs()
	if _, r := s.do("POST", "/v1/products/bulk", fmt.Sprintf(`{"ids":[%q,%q],"visible":true}`, ids[101], ids[103])); r["changed"] != 2.0 {
		t.Fatalf("отметить = %v", r)
	}
	page := `{"blocks":[{"id":"header","type":"header","v":1,"props":{}},` +
		`{"id":"hero","type":"banner","v":1,"props":{"heading":"%s"}},` +
		`{"id":"grid","type":"product_grid","v":1,"props":{"source":{"kind":"manual","nmIds":[103,101,102]}}}]}`
	if code, _ := s.do("PUT", "/v1/site/pages/"+s.pageID("catalog"), fmt.Sprintf(page, "Зима")); code != 200 {
		t.Fatalf("сохранить страницу = %d", code)
	}
	if job := s.publish(); job["status"] != "done" {
		t.Fatalf("публикация №1 = %v", job)
	}
	_, site := s.do("GET", "/v1/site", "")
	slug := site["slug"].(string)
	m := storefront(t, a, slug)
	catalog := m["catalog"].(map[string]any)
	blocks := catalog["blocks"].([]any)
	if len(blocks) != 3 || blocks[1].(map[string]any)["props"].(map[string]any)["heading"] != "Зима" {
		t.Fatalf("блоки главной = %v", blocks)
	}
	// Ручной выбор: порядок продавца, скрытая шапка (102) не попала; у куртки — фото.
	items = blocks[2].(map[string]any)["data"].(map[string]any)["items"].([]any)
	if len(items) != 2 || items[0].(map[string]any)["nmId"] != 103.0 || items[1].(map[string]any)["image"].(map[string]any)["src"] != "https://cdn/1.webp" {
		t.Fatalf("товары сетки = %v", items)
	}
	if products := m["products"].([]any); len(products) != 2 {
		t.Fatalf("товары версии = %v", products)
	}
	if code, _, doc := a.public("/public/v1/sites/"+slug+"/products/101", ""); code != 200 || !strings.Contains(doc, "/go/101?b=") {
		t.Fatalf("страница куртки = %d", code)
	}

	if code, _ := s.do("PUT", "/v1/site/pages/"+s.pageID("catalog"), fmt.Sprintf(page, "Весна")); code != 200 {
		t.Fatal("правка страницы")
	}
	s.publish()
	heading := func() any {
		return storefront(t, a, slug)["catalog"].(map[string]any)["blocks"].([]any)[1].(map[string]any)["props"].(map[string]any)["heading"]
	}
	if v := s.versions(); len(v) != 2 || v[0].(map[string]any)["number"] != 2.0 || heading() != "Весна" {
		t.Fatalf("версия №2: %v, заголовок %v", v, heading())
	}
	if code, _ := s.do("POST", "/v1/site/versions/1/restore", ""); code != 200 || heading() != "Зима" || len(s.versions()) != 2 {
		t.Fatalf("откат на №1 = %d, заголовок %v", code, heading())
	}

	// Изоляция: второй продавец не видит версий и задач первого.
	other := a.login("seller-2", wbCard(201, "Панама"))
	other.waitRun()
	_, ref := s.do("POST", "/v1/site/publish", "")
	if code, _ := other.do("GET", "/v1/jobs/"+ref["jobId"].(string), ""); code != 404 {
		t.Fatalf("чужая задача = %d", code)
	}
	if code, _ := other.do("GET", "/v1/site/versions/1", ""); code != 404 || len(other.versions()) != 0 {
		t.Fatalf("чужая версия = %d", code)
	}
}

// storefront — манифест так, как его читает витрина: без cookie.
func storefront(t *testing.T, a *app, slug string) map[string]any {
	t.Helper()
	code, _, body := a.public("/public/v1/sites/"+slug, "")
	var m map[string]any
	if err := json.Unmarshal([]byte(body), &m); code != 200 || err != nil {
		t.Fatalf("витрина %s = %d %v", slug, code, err)
	}
	return m
}

// НФТ-2: продавец не видит и не может изменить чужие данные, чужое отвечает 404.
func TestSellersAreIsolated(t *testing.T) {
	a := newApp(t)
	a.startWorker()
	north := a.login("seller-north", wbCard(101, "Куртка"))
	south := a.login("seller-south", wbCard(201, "Панама"))
	north.waitRun()
	south.waitRun()

	_, list := north.do("GET", "/v1/products?limit=10", "")
	if list["total"] != 1.0 {
		t.Fatalf("север видит %v товаров", list["total"])
	}
	northProduct := list["items"].([]any)[0].(map[string]any)["id"].(string)
	northPage := north.pageID("catalog")

	if code, _ := south.do("GET", "/v1/products/"+northProduct, ""); code != 404 {
		t.Fatalf("чужой товар = %d", code)
	}
	if code, _ := south.do("PUT", "/v1/site/pages/"+northPage, gridWith(201)); code != 404 {
		t.Fatalf("чужая страница = %d", code)
	}
	_, site := north.do("GET", "/v1/site", "")
	if blocks := site["pages"].([]any)[0].(map[string]any)["blocks"].([]any); len(blocks) != 3 {
		t.Fatalf("страница севера изменилась: %v", blocks)
	}

	// Чужой товар нельзя поставить на свою страницу: проверка идет по базе.
	southPage := south.pageID("catalog")
	code, problem := south.do("PUT", "/v1/site/pages/"+southPage, gridWith(201, 101))
	if code != 422 {
		t.Fatalf("чужой nmID = %d %v", code, problem)
	}
	fieldErr := problem["errors"].([]any)[0].(map[string]any)
	if fieldErr["blockId"] != "grid" || !strings.Contains(fieldErr["message"].(string), "101") {
		t.Fatalf("errors = %v", problem["errors"])
	}
	if code, _ := south.do("PUT", "/v1/site/pages/"+southPage, gridWith(201)); code != 200 {
		t.Fatalf("свой nmID = %d", code)
	}

	// Без сессии закрыты все ручки кабинета.
	anon := seller{a: a, c: a.srv.Client()}
	for _, path := range []string{"/v1/me", "/v1/products", "/v1/products/" + northProduct, "/v1/site", "/v1/sync/runs"} {
		if code, _ := anon.do("GET", path, ""); code != 401 {
			t.Errorf("GET %s без сессии = %d", path, code)
		}
	}
	if code, _ := anon.do("PUT", "/v1/site/pages/"+northPage, gridWith(101)); code != 401 {
		t.Errorf("PUT без сессии = %d", code)
	}
}

// WB отозвал токен: импорт завершается ошибкой сразу, без повторов.
func TestImportWithRevokedToken(t *testing.T) {
	a := newApp(t)
	s := a.login("seller-1")
	a.wbCards[s.token] = fakeCards{err: wb.ErrUnauthorized}
	a.startWorker()

	if run := s.waitRun(); run["status"] != "failed" {
		t.Fatalf("run = %v", run)
	}
	var status string
	var attempts int
	_ = a.pdb.Pool.QueryRow(context.Background(), `SELECT status, attempts FROM jobs`).Scan(&status, &attempts)
	if status != "failed" || attempts != 1 {
		t.Fatalf("job = %s, попыток %d", status, attempts)
	}
}

// WB недоступен дольше, чем у задачи есть попыток: продавец должен увидеть, что
// импорт не удался, а не вечное «идет импорт».
func TestImportGivesUpAfterLastAttempt(t *testing.T) {
	a := newApp(t)
	s := a.login("seller-1")
	a.wbCards[s.token] = fakeCards{err: fmt.Errorf("%w: status 503", wb.ErrUnavailable)}
	if _, err := a.pdb.Pool.Exec(context.Background(), `UPDATE jobs SET max_attempts = 1`); err != nil {
		t.Fatal(err)
	}
	a.startWorker()

	if run := s.waitRun(); run["status"] != "failed" || run["finishedAt"] == nil {
		t.Fatalf("run = %v", run)
	}
	var status string
	_ = a.pdb.Pool.QueryRow(context.Background(), `SELECT status FROM jobs`).Scan(&status)
	if status != "failed" {
		t.Fatalf("job = %s", status)
	}
	// Сбой был временным: следующий вход ставит новый импорт, старый ему не мешает.
	a.wbCards[s.token] = fakeCards{cards: []wb.Card{wbCard(101, "Куртка")}}
	if code, _ := s.do("POST", "/v1/session", `{"token":"`+s.token+`"}`); code != 200 {
		t.Fatalf("relogin = %d", code)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		_, list := s.do("GET", "/v1/products?limit=10", "")
		if list["total"] == 1.0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("повторный импорт не прошел: %v", list)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
