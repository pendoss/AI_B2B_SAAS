package blocks

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// Эталоны testdata/pages/*.json — общие с тестами витрины (web/storefront): Go собирает
// ровно такой документ, витрина рисует его без ошибок. Обновить: go test ./internal/blocks -update
var update = flag.Bool("update", false, "перезаписать эталоны testdata/pages")

var (
	shop   = Shop{Slug: "sever", Title: "Север"}
	jacket = Product{NmID: 101, Title: "Куртка зимняя", Brand: "Север", VendorCode: "K-1", Subject: "Куртки", Description: "Тёплая куртка на зиму.",
		Photos: []Image{{Src: "https://cdn/1.webp", Alt: "Куртка зимняя"}, {Src: "https://cdn/2.webp", Alt: "Куртка зимняя"}},
		Specs:  []Characteristic{{Name: "Цвет", Value: "красный, синий"}}, AddedAt: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
		Rating: Rating{Value: 4.5, Count: 2},
		Reviews: []Review{
			{Rating: 5, Text: "Тёплая, не продувает.", Pros: "Капюшон", Author: "Анна", Answer: "Спасибо!", Date: "2026-12-01"},
			{Rating: 3, Text: "Маломерит.", Author: "Иван", Date: "2026-11-20"},
		}}
	hat      = Product{NmID: 102, Title: "Шапка", Subject: "Шапки", AddedAt: time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)}
	scarf    = Product{NmID: 103, Title: "Шарф", Subject: "Куртки", Photos: []Image{{Src: "https://cdn/3.webp", Alt: "Шарф"}}, AddedAt: time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)}
	products = []Product{jacket, hat, scarf} // порядок продавца
)

func block(id, typ string, props map[string]any) Block {
	return Block{ID: id, Type: typ, V: 1, Props: props}
}

var (
	scrollTo      = func(id string) map[string]any { return map[string]any{"type": "scroll_to", "blockId": id} }
	catalogBlocks = []Block{
		block("header", "header", map[string]any{"showLogo": true, "logo": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.webp", "links": []any{map[string]any{"label": "Товары", "action": scrollTo("grid")}}}),
		block("hero", "banner", map[string]any{"heading": "Зима", "image": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.jpg", "cta": map[string]any{"label": "Смотреть", "action": scrollTo("grid")}}),
		block("why", "features", map[string]any{"heading": "Почему мы", "items": []any{map[string]any{"title": "Доставка", "text": "WB за 1–3 дня"}}}),
		block("grid", "product_grid", map[string]any{"source": map[string]any{"kind": "all_visible"}, "columns": 4.0}),
		block("picked", "product_grid", map[string]any{"source": map[string]any{"kind": "manual", "nmIds": []any{103.0, 999.0, 101.0}}}),
		block("footer", "footer", map[string]any{"phone": "+7 (900) 123-45-67", "telegram": "@sever_shop", "whatsapp": ""}),
	}
	productBlocks = []Block{
		block("header", "header", nil),
		block("gallery", "product_gallery", nil),
		block("info", "product_info", map[string]any{"showBrand": true}),
		block("about", "product_description", nil),
		block("specs", "product_specs", nil),
		block("reviews", "reviews", map[string]any{"layout": "carousel", "minRating": 4.0, "showAuthor": true}),
		block("more", "product_grid", map[string]any{"source": map[string]any{"kind": "same_subject"}, "heading": "Похожие"}),
	}
)

// Остальные варианты блоков — для скриншотных тестов (web/visual): товар с длинными текстами и
// пятью фото, другие настройки каждого блока.
var (
	coat = Product{NmID: 201, Title: "Пальто шерстяное двубортное с поясом и отложным воротником", Brand: "Север", VendorCode: "P-7/22", Subject: "Куртки",
		Description: "Пальто из плотной шерсти.\nПодкладка — вискоза.\n\nПодходит для зимы до −15 °C, стирка только сухая.",
		Photos:      photos("Пальто", 4, 5, 6, 7, 8),
		Specs: []Characteristic{{Name: "Состав", Value: "шерсть 80 %, полиамид 20 %"}, {Name: "Цвет", Value: "бежевый"},
			{Name: "Страна производства", Value: "Россия"}, {Name: "Пол", Value: "женский"}},
		AddedAt: time.Date(2026, 11, 4, 0, 0, 0, 0, time.UTC), Rating: Rating{Value: 5, Count: 21},
		Reviews: []Review{
			{Rating: 4, Text: "Село хорошо, ткань плотная и не мнётся.", Pros: "Пояс, подкладка", Cons: "Длинные рукава", Date: "2026-12-03"},
			{Rating: 2, Cons: "Пришло с затяжкой", Answer: "Заменим — напишите в чат Wildberries.", Date: "2026-11-30"},
			{Rating: 5, Text: "Отлично!", Date: "2026-11-21"},
		}}
	variants             = append([]Product{coat}, products...)
	catalogVariantBlocks = []Block{
		block("header", "header", map[string]any{"showLogo": true, "sticky": false, "links": []any{
			map[string]any{"label": "О магазине", "action": scrollTo("about")},
			map[string]any{"label": "Блог", "action": openURL("https://example.com/blog")}}}),
		block("hero-l", "banner", map[string]any{"heading": "Новая зимняя коллекция уже на витрине", "subheading": "Куртки, пальто и шапки — с доставкой Wildberries", "height": "l",
			"cta": map[string]any{"label": "Читать", "action": openURL("https://example.com/blog")}}),
		block("hero-s", "banner", map[string]any{"heading": "Скидки", "height": "s"}),
		block("about", "text", map[string]any{"heading": "О магазине", "body": "Шьём тёплые вещи с 2015 года.\nСвой цех в Архангельске.\n\nОтвечаем на вопросы каждый день.", "align": "center"}),
		block("sizes", "text", map[string]any{"body": "Размеры — по таблице Wildberries, вещи идут в размер."}),
		block("why", "features", map[string]any{"items": []any{
			map[string]any{"title": "Доставка", "text": "WB за 1–3 дня"}, map[string]any{"title": "Возврат", "text": "14 дней без вопросов"},
			map[string]any{"title": "Своё производство", "text": ""}, map[string]any{"title": "Гарантия", "text": "Год на швы и фурнитуру"}}}),
		block("new", "product_grid", map[string]any{"heading": "Новинки", "sort": "new", "columns": 5.0}),
		block("pair", "product_grid", map[string]any{"columns": 2.0, "limit": 2.0, "showRating": false}),
		block("footer", "footer", map[string]any{"text": "ИП Северов С. С., ОГРНИП 300000000000000", "whatsapp": "+7 900 123-45-67",
			"links": []any{map[string]any{"label": "Доставка", "action": openURL("https://example.com/d")}, map[string]any{"label": "Наверх", "action": scrollTo("header")}}}),
	}
	productVariantBlocks = []Block{
		block("header", "header", map[string]any{"showLogo": false}),
		block("gallery", "product_gallery", map[string]any{"layout": "side", "zoom": false}),
		block("info", "product_info", map[string]any{"showVendorCode": true}),
		block("about", "product_description", map[string]any{"collapsed": true}),
		block("specs", "product_specs", map[string]any{"limit": 3.0}),
		block("reviews", "reviews", map[string]any{"layout": "list"}),
		block("why", "features", map[string]any{"heading": "Почему мы", "items": []any{map[string]any{"title": "Доставка", "text": "WB за 1–3 дня"}, map[string]any{"title": "Возврат", "text": "14 дней"}}}),
		block("more", "product_grid", map[string]any{"heading": "Ещё товары", "columns": 3.0}),
		block("footer", "footer", map[string]any{"phone": "+7 (900) 123-45-67", "telegram": "sever_shop"}),
	}
)

func openURL(url string) map[string]any {
	return map[string]any{"type": "open_url", "url": url, "newTab": true}
}

func photos(alt string, numbers ...int) []Image {
	out := []Image{}
	for _, n := range numbers {
		out = append(out, Image{Src: fmt.Sprintf("https://cdn/%d.webp", n), Alt: alt})
	}
	return out
}

func golden(t *testing.T, name string, doc Doc) {
	t.Helper()
	got, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')
	path := filepath.Join("..", "..", "testdata", "pages", name)
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (go test ./internal/blocks -update)", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("%s отличается от сборки:\n%s", name, got)
	}
}

func TestGoldenPages(t *testing.T) {
	golden(t, "catalog.json", CatalogDoc(shop, "Север — одежда", catalogBlocks, products))
	golden(t, "product.json", ProductDoc(shop, productBlocks, products, jacket))
	golden(t, "catalog-variants.json", CatalogDoc(shop, "Север — все блоки", catalogVariantBlocks, variants))
	golden(t, "product-variants.json", ProductDoc(shop, productVariantBlocks, variants, coat))
	golden(t, "empty.json", ProductDoc(shop, productBlocks, []Product{hat}, hat)) // ни фото, ни описания, ни соседей
}

// Документ будущей версии (неизвестный тип, v новее) читается без ошибок: витрина его пропускает.
func TestUnknownBlockDocDecodes(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "pages", "unknown.json"))
	if err != nil {
		t.Fatal(err)
	}
	var d Doc
	if err := json.Unmarshal(raw, &d); err != nil || d.Schema != PageSchema || len(d.Blocks) < 2 {
		t.Fatalf("unknown.json: %v %+v", err, d)
	}
}

func TestGrid(t *testing.T) {
	nm := func(cards []Card) []int64 {
		out := []int64{}
		for _, c := range cards {
			out = append(out, c.NmID)
		}
		return out
	}
	cases := []struct {
		name    string
		props   map[string]any
		current *Product
		want    []int64
		total   int
	}{
		{"все видимые в порядке продавца", map[string]any{}, nil, []int64{101, 102, 103}, 3},
		{"новые первыми", map[string]any{"sort": "new"}, nil, []int64{102, 103, 101}, 3},
		{"лимит режет, total — до лимита", map[string]any{"limit": 2.0}, nil, []int64{101, 102}, 3},
		{"ручной выбор: порядок выбора, скрытые и чужие пропущены", map[string]any{"source": map[string]any{"kind": "manual", "nmIds": []any{103.0, 7.0, 101.0}}}, nil, []int64{103, 101}, 2},
		{"на странице товара без него самого", map[string]any{}, &jacket, []int64{102, 103}, 2},
		{"похожие: тот же предмет WB, без самого товара", map[string]any{"source": map[string]any{"kind": "same_subject"}}, &jacket, []int64{103}, 1},
		{"похожие на главной — все видимые", map[string]any{"source": map[string]any{"kind": "same_subject"}}, nil, []int64{101, 102, 103}, 3},
		{"лимит больше, чем товаров", map[string]any{"limit": 100.0}, nil, []int64{101, 102, 103}, 3},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cards, total := grid(block("g", "product_grid", c.props), products, c.current)
			if got := nm(cards); total != c.total || !slices.Equal(got, c.want) {
				t.Fatalf("got %v total %d, want %v total %d", got, total, c.want, c.total)
			}
		})
	}
	// Рейтинг в карточке: по умолчанию есть (если у товара есть отзывы), showRating=false — нет.
	if cards, _ := grid(block("g", "product_grid", nil), products, nil); cards[0].Rating == nil || cards[0].Rating.Value != 4.5 || cards[1].Rating != nil {
		t.Fatalf("рейтинг по умолчанию: %+v", cards)
	}
	if cards, _ := grid(block("g", "product_grid", map[string]any{"showRating": false}), products, nil); cards[0].Rating != nil {
		t.Fatalf("showRating=false: %+v", cards[0])
	}
	if cards, total := grid(block("g", "product_grid", nil), nil, nil); len(cards) != 0 || total != 0 || cards == nil {
		t.Fatalf("пусто: %v %d", cards, total)
	}
}

func TestReviews(t *testing.T) {
	list := []Review{{Rating: 5, Author: "А", Date: "3"}, {Rating: 2, Author: "Б", Date: "2"}, {Rating: 4, Author: "В", Date: "1"}}
	dates := func(rs []Review) string {
		out := ""
		for _, r := range rs {
			out += r.Date + r.Author
		}
		return out
	}
	cases := []struct {
		name  string
		props map[string]any
		want  string
		total int
	}{
		{"по умолчанию: все, без имён", nil, "321", 3},
		{"оценка не ниже 4", map[string]any{"minRating": 4.0}, "31", 2},
		{"лимит режет, total — до лимита", map[string]any{"limit": 1.0, "showAuthor": true}, "3А", 3},
		{"имена — только при showAuthor", map[string]any{"showAuthor": true}, "3А2Б1В", 3},
		{"показ включён явно", map[string]any{"show": true}, "321", 3},
		{"показ выключен", map[string]any{"show": false}, "", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, total := reviews(block("r", "reviews", c.props), list)
			if dates(got) != c.want || total != c.total {
				t.Fatalf("got %q total %d, want %q total %d", dates(got), total, c.want, c.total)
			}
		})
	}
	if got, total := reviews(block("r", "reviews", nil), nil); got == nil || total != 0 {
		t.Fatalf("пусто — пустой список, не null: %#v", got)
	}
	if list[0].Author != "А" {
		t.Fatal("исходный список изменён")
	}
}

func TestResolveBlocks(t *testing.T) {
	// Блоки товара на главной не собираются; незнакомый тип пропускается; props не null.
	list := []Block{block("g", "product_gallery", nil), block("x", "countdown", nil), {ID: "t", Type: "text", V: 1}}
	got := resolve(list, shop, products, nil)
	if len(got) != 1 || got[0].ID != "t" || got[0].Props == nil || got[0].Data == nil {
		t.Fatalf("resolve = %+v", got)
	}

	doc := ProductDoc(shop, []Block{block("info", "product_info", nil)}, products, jacket)
	buy := doc.Blocks[0].Data["buy"].(Action)
	if buy.Type != "buy_on_wb" || buy.NmID != 101 || buy.Href != "/go/101?b=info" {
		t.Fatalf("buy = %+v", buy)
	}
	if doc.Page.Path != "/p/101-kurtka-zimnyaya" || doc.Page.SEO.Title != "Куртка зимняя — Север" {
		t.Fatalf("page = %+v", doc.Page)
	}
}

func TestMediaHelpers(t *testing.T) {
	f := strings.Repeat("b", 64) + ".png"
	list := []Block{block("h", "header", map[string]any{"logo": f}), block("b", "banner", map[string]any{"image": "", "heading": "x"}), block("t", "text", nil)}
	if got := MediaFiles(list); len(got) != 1 || got[0] != f {
		t.Fatalf("MediaFiles = %v", got)
	}
	if errs := ForeignMedia(list, []string{f}); len(errs) != 1 || errs[0].BlockID != "h" || errs[0].Field != "logo" {
		t.Fatalf("ForeignMedia = %v", errs)
	}
	if errs := ForeignMedia(list, nil); errs != nil {
		t.Fatalf("нет пропавших: %v", errs)
	}
	got := resolve(list, shop, nil, nil)
	if logo := got[0].Data["logo"].(Image); logo.Src != "/img/"+f || logo.Alt != "Север" {
		t.Fatalf("logo = %+v", logo)
	}
	if _, has := got[1].Data["image"]; has {
		t.Fatal("пустая картинка не попадает в data")
	}
	if msg := mediaFile("../x.png"); msg == "" {
		t.Fatal("путь вместо имени принят")
	}
}

func TestContacts(t *testing.T) {
	got := contacts(map[string]any{"phone": "+7 (900) 123-45-67", "whatsapp": "8 900 1234567", "telegram": "@sever_shop"})
	want := []Contact{
		{Kind: "phone", Label: "+7 (900) 123-45-67", Href: "tel:+79001234567"},
		{Kind: "whatsapp", Label: "WhatsApp", Href: "https://wa.me/89001234567"},
		{Kind: "telegram", Label: "@sever_shop", Href: "https://t.me/sever_shop"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("contacts = %+v", got)
	}
	if got := contacts(map[string]any{"phone": ""}); got == nil || len(got) != 0 {
		t.Fatalf("пустые — пустой список, не null: %#v", got)
	}
}

func TestProductPathAndExcerpt(t *testing.T) {
	for title, want := range map[string]string{"Куртка зимняя": "/p/5-kurtka-zimnyaya", "!!": "/p/5", "": "/p/5"} {
		if got := ProductPath(5, title); got != want {
			t.Errorf("ProductPath(%q) = %q, want %q", title, got, want)
		}
	}
	for _, c := range []struct{ in, want string }{
		{"коротко", "коротко"},
		{"  два   слова  ", "два слова"},
		{"слово слово слово", "слово…"},
		{"оченьдлинноеслово", "оченьдлинн…"},
	} {
		max := 10
		if got := excerpt(c.in, max); got != c.want {
			t.Errorf("excerpt(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
