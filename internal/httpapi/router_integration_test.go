//go:build integration

package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/gateway/wb"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/httpapi"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/accounts"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/jobs"
	mediarepo "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/media"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/overrides"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/publishing"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/sites"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/testdb"
	mediasvc "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/media"
	productsvc "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/products"
	pubsvc "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/publishing"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/session"
	sitesvc "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/sites"
)

type okWB struct{}

func (okWB) Ping(context.Context, wb.API) error { return nil }
func (okWB) SellerInfo(context.Context) (wb.SellerInfo, error) {
	return wb.SellerInfo{TradeMark: "Север"}, nil
}

func TestSessionFlow(t *testing.T) {
	pdb := testdb.Open(t)
	svc := &session.Service{DB: pdb, Repo: accounts.New(pdb), Tokens: testdb.NewTokens(), Jobs: jobs.New(pdb),
		NewWB: func(string, bool) session.WBClient { return okWB{} }}
	h := httpapi.New(httpapi.Deps{Sessions: svc, Catalog: catalog.New(pdb),
		Products: &productsvc.Service{Overrides: overrides.New(pdb), Catalog: catalog.New(pdb)}, Sites: &sitesvc.Service{Repo: sites.New(pdb)},
		Publishing: &pubsvc.Service{Tx: pdb, Repo: publishing.New(pdb), Jobs: jobs.New(pdb)}, Jobs: jobs.New(pdb), Media: &mediasvc.Service{Repo: mediarepo.New(pdb)}, StorefrontBase: "https://wbsite.larek.tech",
		AllowedOrigin: func(o string) bool { return o == "https://wbsite-admin.larek.tech" }})
	srv := httptest.NewTLSServer(h) // __Host- cookie требует Secure
	defer srv.Close()
	jar, _ := cookiejar.New(nil)
	c := srv.Client()
	c.Jar = jar

	do := func(method, path, body, origin string) *http.Response {
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		resp, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}

	if r := do("GET", "/v1/me", "", ""); r.StatusCode != 401 {
		t.Fatalf("me before login = %d", r.StatusCode)
	}
	if r := do("POST", "/v1/session", `{"token":"x"}`, "https://wbsite-admin.larek.tech"); r.StatusCode != 400 {
		t.Fatalf("short token = %d", r.StatusCode)
	}
	tok := testdb.WBToken("seller-1", wb.ScopeContent)
	r := do("POST", "/v1/session", `{"token":"`+tok+`"}`, "https://wbsite-admin.larek.tech")
	var p map[string]any
	_ = json.NewDecoder(r.Body).Decode(&p)
	if r.StatusCode != 422 || !strings.Contains(p["detail"].(string), "Вопросы и отзывы") {
		t.Fatalf("missing scope = %d %v", r.StatusCode, p)
	}
	if r := do("POST", "/v1/session", `{"token":"`+tok+`"}`, "https://evil.example"); r.StatusCode != 403 {
		t.Fatalf("foreign origin = %d", r.StatusCode)
	}

	tok = testdb.WBToken("seller-1", wb.ScopeContent, wb.ScopeFeedbacks, wb.ScopeReadOnly)
	r = do("POST", "/v1/session", `{"token":"`+tok+`"}`, "https://wbsite-admin.larek.tech")
	if r.StatusCode != 200 {
		t.Fatalf("login = %d", r.StatusCode)
	}
	if !strings.Contains(r.Header.Get("Set-Cookie"), "__Host-wbsite_session=") || !strings.Contains(r.Header.Get("Set-Cookie"), "HttpOnly") {
		t.Fatalf("cookie = %q", r.Header.Get("Set-Cookie"))
	}
	var me map[string]any
	_ = json.NewDecoder(r.Body).Decode(&me)
	tokv := me["token"].(map[string]any)
	if me["shopName"] != "Север" || tokv["last4"] != tok[len(tok)-4:] || tokv["readOnly"] != true || me["site"].(map[string]any)["slug"] != "sever" {
		t.Fatalf("me = %v", me)
	}

	if r := do("GET", "/v1/me", "", ""); r.StatusCode != 200 {
		t.Fatalf("me after login = %d", r.StatusCode)
	}
	r = do("GET", "/v1/products?limit=10", "", "")
	var list map[string]any
	_ = json.NewDecoder(r.Body).Decode(&list)
	if r.StatusCode != 200 || list["total"].(float64) != 0 {
		t.Fatalf("products = %d %v", r.StatusCode, list)
	}
	if r := do("GET", "/v1/sync/runs", "", ""); r.StatusCode != 200 {
		t.Fatalf("runs = %d", r.StatusCode)
	}

	// Конструктор: витрина с двумя страницами по умолчанию; сохранение проверяет блоки.
	r = do("GET", "/v1/site", "", "")
	var site struct {
		Slug  string
		Pages []struct {
			ID     string `json:"id"`
			Kind   string
			Blocks []map[string]any
		}
	}
	_ = json.NewDecoder(r.Body).Decode(&site)
	if r.StatusCode != 200 || site.Slug != "sever" || len(site.Pages) != 2 || site.Pages[0].Kind != "catalog" || len(site.Pages[0].Blocks) != 3 {
		t.Fatalf("site = %d %+v", r.StatusCode, site)
	}
	catalogPage := "/v1/site/pages/" + site.Pages[0].ID
	bad := `{"blocks":[{"id":"g","type":"product_gallery","v":1,"props":{}}]}`
	if r := do("PUT", catalogPage, bad, "https://wbsite-admin.larek.tech"); r.StatusCode != 422 {
		t.Fatalf("invalid page = %d", r.StatusCode)
	}
	good := `{"blocks":[{"id":"hero","type":"banner","v":1,"props":{"heading":"Осенняя коллекция","height":"m"}}]}`
	if r := do("PUT", catalogPage, good, "https://wbsite-admin.larek.tech"); r.StatusCode != 200 {
		t.Fatalf("save page = %d", r.StatusCode)
	}
	r = do("GET", "/v1/site", "", "")
	_ = json.NewDecoder(r.Body).Decode(&site)
	if len(site.Pages[0].Blocks) != 1 || site.Pages[0].Blocks[0]["id"] != "hero" {
		t.Fatalf("saved = %+v", site.Pages[0].Blocks)
	}
	if r := do("DELETE", "/v1/session", "", "https://wbsite-admin.larek.tech"); r.StatusCode != 204 {
		t.Fatalf("logout = %d", r.StatusCode)
	}
	if r := do("GET", "/v1/me", "", ""); r.StatusCode != 401 {
		t.Fatalf("me after logout = %d", r.StatusCode)
	}
}
