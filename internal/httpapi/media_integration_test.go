//go:build integration

package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"sync"
	"testing"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/gateway/s3"
)

// memStore — хранилище в памяти вместо S3 (S3 в CI нет; клиент S3 проверен отдельно).
type memStore struct {
	mu   sync.Mutex
	objs map[string][]byte
}

func newMemStore() *memStore { return &memStore{objs: map[string][]byte{}} }

func (m *memStore) Key(rel string) string { return "env/test/" + rel }
func (m *memStore) Put(_ context.Context, key, _ string, body []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.objs[key] = append([]byte{}, body...)
	return nil
}
func (m *memStore) Get(_ context.Context, key string) (io.ReadCloser, string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.objs[key]
	if !ok {
		return nil, "", s3.ErrNotFound
	}
	return io.NopCloser(bytes.NewReader(b)), "", nil
}

// upload — как админка: multipart с kind и file.
func (s seller) upload(kind string, data []byte) (int, map[string]any) {
	s.a.t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	_ = w.WriteField("kind", kind)
	part, _ := w.CreateFormFile("file", "image")
	_, _ = part.Write(data)
	_ = w.Close()
	req, _ := http.NewRequest("POST", s.a.srv.URL+"/v1/media", &b)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Origin", adminOrigin)
	resp, err := s.c.Do(req)
	if err != nil {
		s.a.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func (s seller) get(path string) (int, string) {
	s.a.t.Helper()
	resp, err := s.c.Get(s.a.srv.URL + path)
	if err != nil {
		s.a.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

// Свои картинки: загрузка с проверкой формата, баннер с фоном, картинка на витрине только
// после публикации; чужую картинку не поставить на свою страницу и не открыть.
func TestOwnImages(t *testing.T) {
	a := newApp(t)
	a.startWorker()
	s := a.login("seller-1", wbCard(101, "Куртка"))
	s.waitRuns(1)
	png := []byte("\x89PNG\r\n\x1a\nбаннер")

	if code, p := s.upload("banner", []byte(`<svg onload="alert(1)"/>`)); code != 415 {
		t.Fatalf("svg = %d %v", code, p)
	}
	if code, _ := s.upload("logo", append(append([]byte{}, png...), make([]byte, 2<<20)...)); code != 413 {
		t.Fatalf("логотип 2+ МБ = %d", code)
	}
	code, up := s.upload("banner", png)
	file, _ := up["file"].(string)
	if code != 201 || !strings.HasSuffix(file, ".png") {
		t.Fatalf("upload = %d %v", code, up)
	}
	if again, up2 := s.upload("banner", png); again != 201 || up2["file"] != file {
		t.Fatalf("повтор = %d %v", again, up2)
	}
	if code, body := s.get("/v1/media/" + file); code != 200 || body != string(png) {
		t.Fatalf("превью = %d", code)
	}

	page := `{"blocks":[{"id":"hero","type":"banner","v":1,"props":{"heading":"Зима","image":"` + file + `"}},` +
		`{"id":"grid","type":"product_grid","v":1,"props":{}}]}`
	if code, p := s.do("PUT", "/v1/site/pages/"+s.pageID("catalog"), page); code != 200 {
		t.Fatalf("страница = %d %v", code, p)
	}
	_, site := s.do("GET", "/v1/site", "")
	slug := site["slug"].(string)
	public := "/public/v1/sites/" + slug + "/media/" + file
	anon := seller{a: a, c: a.srv.Client()}
	if code, _ := anon.get(public); code != 404 {
		t.Fatalf("картинка черновика открыта публично = %d", code)
	}
	s.do("POST", "/v1/products/bulk", `{"all":true,"visible":true}`)
	s.publish()
	if code, body := anon.get(public); code != 200 || body != string(png) {
		t.Fatalf("картинка витрины = %d", code)
	}
	if m := storefront(t, a, slug); !strings.Contains(mustJSON(m["catalog"]), `"src":"/img/`+file+`"`) {
		t.Fatalf("фон баннера не в документе: %v", m["catalog"])
	}

	// Второй продавец: чужую картинку не поставить и не открыть в кабинете.
	other := a.login("seller-2", wbCard(201, "Панама"))
	other.waitRuns(1)
	code, p := other.do("PUT", "/v1/site/pages/"+other.pageID("catalog"), page)
	if code != 422 || !strings.Contains(mustJSON(p["errors"]), "Картинки нет среди ваших") {
		t.Fatalf("чужая картинка на странице = %d %v", code, p)
	}
	if code, _ := other.get("/v1/media/" + file); code != 404 {
		t.Fatalf("чужая картинка в кабинете = %d", code)
	}
	if code, _ := anon.get("/v1/media/" + file); code != 401 {
		t.Fatalf("без сессии = %d", code)
	}
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
