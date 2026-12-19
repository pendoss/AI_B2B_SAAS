package publishing

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/blocks"
	repo "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/publishing"
)

type tx struct{}

func (tx) Do(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }

type fakeRepo struct {
	draft    repo.Draft
	err      error
	inserted struct {
		id, site uuid.UUID
		manifest []byte
		docs     map[int64][]byte
	}
	shown    uuid.UUID
	found    bool
	version  uuid.UUID
	body     []byte
	versions []repo.Version
}

func (f *fakeRepo) Draft(context.Context, uuid.UUID) (repo.Draft, error) { return f.draft, f.err }
func (f *fakeRepo) InsertVersion(_ context.Context, id, site uuid.UUID, m []byte, docs map[int64][]byte) (int, error) {
	f.inserted.id, f.inserted.site, f.inserted.manifest, f.inserted.docs = id, site, m, docs
	return 2, nil
}
func (f *fakeRepo) Show(_ context.Context, _, v uuid.UUID) error { f.shown = v; return nil }
func (f *fakeRepo) Versions(context.Context, uuid.UUID) ([]repo.Version, error) {
	return f.versions, f.err
}
func (f *fakeRepo) Version(context.Context, uuid.UUID, int) (repo.Version, bool, error) {
	return repo.Version{Number: 1}, f.found, f.err
}
func (f *fakeRepo) Restore(context.Context, uuid.UUID, int) (bool, error) { return f.found, f.err }
func (f *fakeRepo) Unpublish(context.Context, uuid.UUID) (bool, error)    { return f.found, f.err }
func (f *fakeRepo) Published(context.Context, string) (uuid.UUID, []byte, bool, error) {
	return f.version, f.body, f.found, f.err
}
func (f *fakeRepo) PublishedProduct(context.Context, string, int64) (uuid.UUID, []byte, bool, error) {
	return f.version, f.body, f.found, f.err
}

type fakeJobs struct {
	id   uuid.UUID
	key  string
	kind string
}

func (f *fakeJobs) EnqueueID(_ context.Context, kind string, _ uuid.UUID, _ any, key string) (uuid.UUID, bool, error) {
	f.kind, f.key = kind, key
	return f.id, f.id != uuid.Nil, nil
}

var (
	ws, siteID = uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	catalogID  = uuid.Must(uuid.NewV7())
	productID  = uuid.Must(uuid.NewV7())
	catalogCfg = `[{"id":"header","type":"header","v":1,"props":{}},{"id":"grid","type":"product_grid","v":1,"props":{"source":{"kind":"all_visible"}}}]`
	productCfg = `[{"id":"gallery","type":"product_gallery","v":1,"props":{}},{"id":"info","type":"product_info","v":1,"props":{}},{"id":"specs","type":"product_specs","v":1,"props":{}}]`
)

func draft() repo.Draft {
	return repo.Draft{
		Site: repo.Site{ID: siteID, Slug: "sever", Title: "Север"},
		Pages: []repo.Page{
			{ID: catalogID, Kind: "catalog", Title: "Север", Blocks: json.RawMessage(catalogCfg)},
			{ID: productID, Kind: "product", Title: "Товар", Blocks: json.RawMessage(productCfg)},
		},
		Products: []repo.Product{
			{NmID: 101, Title: "Куртка", Photos: []string{"https://cdn/1.webp"},
				Characteristics: json.RawMessage(`[{"name":"Цвет","value":["красный","синий"]}]`),
				Rating:          4.5, ReviewCount: 2,
				Reviews: []repo.Review{{Rating: 5, Text: "Тёплая", Author: "Анна", CreatedAt: time.Date(2026, 12, 1, 21, 0, 0, 0, time.FixedZone("MSK", 3*3600))}}},
			{NmID: 102, Title: "Шапка"},
		},
	}
}

func TestCheck(t *testing.T) {
	if errs := Check(draft()); len(errs) != 0 {
		t.Fatalf("valid draft: %v", errs)
	}
	cases := []struct {
		name string
		edit func(*repo.Draft)
		want string
	}{
		{"нет видимых товаров", func(d *repo.Draft) { d.Products = nil }, "Отметьте «На витрине» хотя бы у одного товара"},
		{"нет product_info", func(d *repo.Draft) { d.Pages[1].Blocks = json.RawMessage(`[]`) }, "Страница товара: На странице нужен блок «О товаре и кнопка WB»"},
		{"блок не проходит проверку", func(d *repo.Draft) {
			d.Pages[0].Blocks = json.RawMessage(`[{"id":"b","type":"banner","v":1,"props":{"height":"xl"}}]`)
		}, "Главная: Недопустимое значение"},
		{"нет страницы", func(d *repo.Draft) { d.Pages = d.Pages[:1] }, "Страница товара: Страницы нет"},
		{"битый JSON", func(d *repo.Draft) { d.Pages[0].Blocks = json.RawMessage(`{`) }, "Главная: Страница повреждена"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := draft()
			c.edit(&d)
			errs := Check(d)
			if len(errs) == 0 || !strings.Contains(errs.Error(), c.want) || !errors.Is(errs, ErrPermanent) {
				t.Fatalf("errs = %v", errs)
			}
		})
	}
	// Ошибка блока помнит страницу и блок — админка показывает её у блока.
	d := draft()
	d.Pages[0].Blocks = json.RawMessage(`[{"id":"b","type":"banner","v":1,"props":{"height":"xl"}}]`)
	if e := Check(d)[0]; e.Page != "catalog" || e.BlockID != "b" || e.Field != "height" {
		t.Fatalf("rule error = %+v", e)
	}
}

func TestRequest(t *testing.T) {
	ctx, job := context.Background(), uuid.Must(uuid.NewV7())
	jobs := &fakeJobs{id: job}
	id, err := (&Service{Tx: tx{}, Repo: &fakeRepo{draft: draft()}, Jobs: jobs}).Request(ctx, ws)
	if err != nil || id != job || jobs.kind != "publish_site" || jobs.key != "publish_site:"+siteID.String() {
		t.Fatalf("request: %v %v %+v", id, err, jobs)
	}

	d := draft()
	d.Products = nil
	var invalid Invalid
	if _, err := (&Service{Tx: tx{}, Repo: &fakeRepo{draft: d}, Jobs: &fakeJobs{id: job}}).Request(ctx, ws); !errors.As(err, &invalid) {
		t.Fatalf("invalid: %v", err)
	}
	if _, err := (&Service{Tx: tx{}, Repo: &fakeRepo{draft: draft()}, Jobs: &fakeJobs{}}).Request(ctx, ws); !errors.Is(err, ErrBusy) {
		t.Fatalf("busy: %v", err)
	}
	dbErr := errors.New("db down")
	if _, err := (&Service{Tx: tx{}, Repo: &fakeRepo{err: dbErr}, Jobs: jobs}).Request(ctx, ws); !errors.Is(err, dbErr) {
		t.Fatalf("db: %v", err)
	}
}

func TestPublish(t *testing.T) {
	ctx, vid := context.Background(), uuid.Must(uuid.NewV7())
	r := &fakeRepo{draft: draft()}
	n, err := (&Service{Tx: tx{}, Repo: r, NewID: func() uuid.UUID { return vid }}).Publish(ctx, ws, siteID)
	if err != nil || n != 2 || r.inserted.id != vid || r.inserted.site != siteID || r.shown != vid {
		t.Fatalf("publish: %d %v %+v shown %v", n, err, r.inserted.id, r.shown)
	}
	if len(r.inserted.docs) != 2 || r.inserted.docs[101] == nil {
		t.Fatalf("docs = %v", r.inserted.docs)
	}

	// Черновик изменился после постановки: правила снова проверяются, ошибка — окончательная.
	d := draft()
	d.Products = nil
	if _, err := (&Service{Tx: tx{}, Repo: &fakeRepo{draft: d}}).Publish(ctx, ws, siteID); !errors.Is(err, ErrPermanent) {
		t.Fatalf("invalid: %v", err)
	}
	if _, err := (&Service{Tx: tx{}, Repo: &fakeRepo{draft: draft()}}).Publish(ctx, ws, uuid.Must(uuid.NewV7())); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other site: %v", err)
	}
	if id := (&Service{}).newID(); id.Version() != 7 {
		t.Fatalf("default id = %v", id)
	}
}

func TestSnapshot(t *testing.T) {
	manifest, docs, err := Snapshot(draft())
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	_ = json.Unmarshal(manifest, &m)
	if m["schema"] != "wbsite.site/1" || m["theme"] == nil || len(m["products"].([]any)) != 2 {
		t.Fatalf("manifest = %s", manifest)
	}
	shop := m["shop"].(map[string]any)
	if len(shop) != 2 || shop["slug"] != "sever" || shop["title"] != "Север" {
		t.Fatalf("shop = %v", shop) // ни workspace_id, ни токена — только то, что видно на витрине
	}
	for _, forbidden := range []string{"workspace", "token", ws.String(), siteID.String()} {
		if strings.Contains(string(manifest), forbidden) {
			t.Fatalf("manifest contains %q", forbidden)
		}
	}
	var doc map[string]any
	_ = json.Unmarshal(docs[101], &doc)
	specs := doc["blocks"].([]any)[2].(map[string]any)["data"].(map[string]any)["items"].([]any)
	if doc["page"].(map[string]any)["path"] != "/p/101-kurtka" || specs[0].(map[string]any)["value"] != "красный, синий" {
		t.Fatalf("doc = %s", docs[101])
	}
	if strings.Contains(string(docs[101]), `"shopTitle"`) {
		t.Fatal("в шаблоне нет шапки — её data не должна появиться")
	}
}

func TestVersionsAndPublic(t *testing.T) {
	ctx := context.Background()
	dbErr := errors.New("db down")
	s := func(r *fakeRepo) *Service { return &Service{Repo: r} }

	if _, err := s(&fakeRepo{}).Version(ctx, ws, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("version: %v", err)
	}
	if v, err := s(&fakeRepo{found: true}).Version(ctx, ws, 1); err != nil || v.Number != 1 {
		t.Fatalf("version ok: %v", err)
	}
	if err := s(&fakeRepo{}).Restore(ctx, ws, 9); !errors.Is(err, ErrNotFound) {
		t.Fatalf("restore: %v", err)
	}
	if err := s(&fakeRepo{found: true}).Restore(ctx, ws, 1); err != nil {
		t.Fatalf("restore ok: %v", err)
	}
	if err := s(&fakeRepo{}).Unpublish(ctx, ws); !errors.Is(err, ErrNotPublished) {
		t.Fatalf("unpublish: %v", err)
	}
	if err := s(&fakeRepo{err: dbErr}).Unpublish(ctx, ws); !errors.Is(err, dbErr) {
		t.Fatalf("unpublish db: %v", err)
	}
	if _, err := s(&fakeRepo{err: dbErr}).Versions(ctx, ws); !errors.Is(err, dbErr) {
		t.Fatalf("versions: %v", err)
	}

	v := uuid.Must(uuid.NewV7())
	tag, body, err := s(&fakeRepo{found: true, version: v, body: []byte(`{}`)}).Public(ctx, "sever")
	if err != nil || tag != `"`+v.String()+`"` || string(body) != `{}` {
		t.Fatalf("public: %q %s %v", tag, body, err)
	}
	if _, _, err := s(&fakeRepo{}).PublicProduct(ctx, "sever", 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("public product: %v", err)
	}
	if _, _, err := s(&fakeRepo{err: dbErr}).Public(ctx, "sever"); !errors.Is(err, dbErr) {
		t.Fatalf("public db: %v", err)
	}
}

func TestPreview(t *testing.T) {
	ctx := context.Background()
	svc := &Service{Repo: &fakeRepo{draft: draft()}}
	withReviews := append(decodeOrFail(t, productCfg), blocks.Block{ID: "r", Type: "reviews", V: 1, Props: map[string]any{"showAuthor": true}})

	// Превью страницы товара — ровно тот документ, что публикация кладёт для витрины.
	got, err := svc.Preview(ctx, ws, productID, withReviews, 101)
	if err != nil {
		t.Fatal(err)
	}
	d := draft()
	cfg, _ := json.Marshal(withReviews)
	d.Pages[1].Blocks = cfg
	_, docs, err := Snapshot(d)
	if err != nil {
		t.Fatal(err)
	}
	if body, _ := json.Marshal(got); string(body) != string(docs[101]) {
		t.Fatalf("preview != published:\n%s\n%s", body, docs[101])
	}
	// Отзыв и рейтинг доезжают; дата — по UTC.
	for _, want := range []string{`"text":"Тёплая"`, `"author":"Анна"`, `"date":"2026-12-01"`, `"rating":{"value":4.5,"count":2}`} {
		if !strings.Contains(string(docs[101]), want) {
			t.Fatalf("doc has no %s: %s", want, docs[101])
		}
	}

	// Товар не на витрине — первый видимый; главная — по своим блокам.
	if got, _ := svc.Preview(ctx, ws, productID, withReviews, 999); got.Page.Path != "/p/101-kurtka" {
		t.Fatalf("fallback product = %s", got.Page.Path)
	}
	if got, _ := svc.Preview(ctx, ws, productID, withReviews, 102); got.Page.Path != "/p/102-shapka" {
		t.Fatalf("chosen product = %s", got.Page.Path)
	}
	if got, err := svc.Preview(ctx, ws, catalogID, decodeOrFail(t, catalogCfg), 0); err != nil || got.Page.Kind != "catalog" || len(got.Blocks) != 2 {
		t.Fatalf("catalog = %+v %v", got, err)
	}
	if _, err := svc.Preview(ctx, ws, uuid.Must(uuid.NewV7()), nil, 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other page: %v", err)
	}
	empty := draft()
	empty.Products = nil
	if _, err := (&Service{Repo: &fakeRepo{draft: empty}}).Preview(ctx, ws, productID, withReviews, 0); !errors.Is(err, ErrNoProducts) {
		t.Fatalf("no products: %v", err)
	}
}

func decodeOrFail(t *testing.T, raw string) []blocks.Block {
	t.Helper()
	list, err := decode(json.RawMessage(raw))
	if err != nil {
		t.Fatal(err)
	}
	return list
}
