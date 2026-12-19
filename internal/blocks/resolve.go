package blocks

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/slug"
)

// Сборка отрисовываемого документа wbsite.page/1: конфиг страницы + данные магазина →
// блоки с data. Чистая функция без базы и сети: её проверяют таблицы и эталоны
// testdata/pages, по тем же файлам проверяется рендерер витрины.

const PageSchema = "wbsite.page/1"

// Shop — магазин, для которого собираются страницы.
type Shop struct {
	Slug  string
	Title string
}

// Product — видимый товар с применёнными правками продавца.
type Product struct {
	NmID        int64
	Title       string
	Brand       string
	VendorCode  string
	Subject     string // предмет WB — для «похожих товаров»
	Description string
	Photos      []Image // только видимые, в порядке продавца
	Specs       []Characteristic
	AddedAt     time.Time // для сортировки «новые»
	Rating      Rating    // по всем отзывам WB, не только показанным
	Reviews     []Review  // не скрытые продавцом: закреплённые первыми, затем новые
}

// Rating — средняя оценка товара и число отзывов; Count = 0 — отзывов нет, рейтинга не видно.
type Rating struct {
	Value float64 `json:"value"`
	Count int     `json:"count"`
}

// Review — отзыв покупателя с WB, который продавец не скрыл.
type Review struct {
	Rating int    `json:"rating"`
	Text   string `json:"text,omitempty"`
	Pros   string `json:"pros,omitempty"`
	Cons   string `json:"cons,omitempty"`
	Author string `json:"author,omitempty"` // только при showAuthor
	Answer string `json:"answer,omitempty"` // ответ продавца
	Date   string `json:"date"`             // YYYY-MM-DD
}

type Image struct {
	Src string `json:"src"`
	W   int    `json:"w,omitempty"`
	H   int    `json:"h,omitempty"`
	Alt string `json:"alt"`
}

type Characteristic struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Action — действие по нажатию; type из закрытого списка: open_product, open_page,
// buy_on_wb, open_url, scroll_to. Адреса — от корня витрины.
type Action struct {
	Type    string `json:"type"`
	NmID    int64  `json:"nmId,omitempty"`
	Path    string `json:"path,omitempty"`
	Href    string `json:"href,omitempty"`
	URL     string `json:"url,omitempty"`
	NewTab  bool   `json:"newTab,omitempty"`
	BlockID string `json:"blockId,omitempty"`
}

type Card struct {
	NmID   int64   `json:"nmId"`
	Title  string  `json:"title"`
	Image  *Image  `json:"image"`            // nil — у товара нет видимых фото
	Rating *Rating `json:"rating,omitempty"` // при showRating (по умолчанию да) и если есть отзывы
	Action Action  `json:"action"`
}

type Doc struct {
	Schema string     `json:"schema"`
	Page   PageMeta   `json:"page"`
	Blocks []Rendered `json:"blocks"`
}

type PageMeta struct {
	Kind  string `json:"kind"`
	Path  string `json:"path"`
	Title string `json:"title"`
	SEO   SEO    `json:"seo"`
}

type SEO struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// Rendered — блок конфига и данные, которые подставил сервер.
type Rendered struct {
	Block
	Data map[string]any `json:"data"`
}

// ProductPath — адрес страницы товара: /p/<nmId>-<название латиницей>; значим только nmId.
func ProductPath(nmID int64, title string) string {
	if s := slug.From(title); s != "" {
		return fmt.Sprintf("/p/%d-%s", nmID, s)
	}
	return fmt.Sprintf("/p/%d", nmID)
}

// CatalogDoc собирает главную; title — заголовок страницы из конфига.
func CatalogDoc(shop Shop, title string, list []Block, products []Product) Doc {
	meta := PageMeta{Kind: "catalog", Path: "/", Title: title,
		SEO: SEO{Title: title, Description: shop.Title + " — товары магазина с покупкой на Wildberries"}}
	return Doc{Schema: PageSchema, Page: meta, Blocks: resolve(list, shop, products, nil)}
}

// ProductDoc собирает страницу товара p по шаблону list.
func ProductDoc(shop Shop, list []Block, products []Product, p Product) Doc {
	meta := PageMeta{Kind: "product", Path: ProductPath(p.NmID, p.Title), Title: p.Title,
		SEO: SEO{Title: p.Title + " — " + shop.Title, Description: excerpt(p.Description, 160)}}
	return Doc{Schema: PageSchema, Page: meta, Blocks: resolve(list, shop, products, &p)}
}

// resolve подставляет data; незнакомые типы пропускаются (черновик их и так не пропустит).
func resolve(list []Block, shop Shop, products []Product, current *Product) []Rendered {
	out := make([]Rendered, 0, len(list))
	for _, b := range list {
		data, ok := blockData(b, shop, products, current)
		if !ok {
			continue
		}
		if b.Props == nil {
			b.Props = map[string]any{}
		}
		out = append(out, Rendered{Block: b, Data: data})
	}
	return out
}

func blockData(b Block, shop Shop, products []Product, p *Product) (map[string]any, bool) {
	switch b.Type {
	case "header":
		return withImage(map[string]any{"shopTitle": shop.Title}, "logo", b.Props["logo"], shop.Title), true
	case "banner":
		heading, _ := b.Props["heading"].(string)
		return withImage(map[string]any{}, "image", b.Props["image"], heading), true
	case "text", "features":
		return map[string]any{}, true
	case "footer":
		return map[string]any{"legal": shop.Title, "contacts": contacts(b.Props)}, true
	case "product_grid":
		items, total := grid(b, products, p)
		return map[string]any{"items": items, "total": total}, true
	}
	if p == nil {
		return nil, false // блоки товара — только на странице товара
	}
	switch b.Type {
	case "product_gallery":
		return map[string]any{"media": nonNil(p.Photos)}, true
	case "product_info":
		buy := Action{Type: "buy_on_wb", NmID: p.NmID, Href: fmt.Sprintf("/go/%d?b=%s", p.NmID, b.ID)}
		data := map[string]any{"title": p.Title, "brand": p.Brand, "vendorCode": p.VendorCode, "buy": buy}
		if p.Rating.Count > 0 {
			data["rating"] = p.Rating
		}
		return data, true
	case "product_description":
		return map[string]any{"text": p.Description}, true
	case "product_specs":
		return map[string]any{"items": nonNil(p.Specs)}, true
	case "reviews":
		items, total := reviews(b, p.Reviews)
		return map[string]any{"items": items, "total": total}, true
	}
	return nil, false
}

// grid — карточки сетки: все видимые или выбранные вручную (только видимые из них),
// сортировка, лимит. На странице товара сам товар в сетку не попадает.
func grid(b Block, products []Product, current *Product) ([]Card, int) {
	var picked []Product
	if ids := manualNmIDs(b); len(ids) > 0 {
		byID := map[int64]Product{}
		for _, p := range products {
			byID[p.NmID] = p
		}
		for _, id := range ids {
			if p, ok := byID[id]; ok {
				picked = append(picked, p)
			}
		}
	} else {
		picked = slices.Clone(products)
	}
	if src, _ := b.Props["source"].(map[string]any); src["kind"] == "same_subject" && current != nil {
		picked = slices.DeleteFunc(picked, func(p Product) bool { return p.Subject != current.Subject })
	}
	if current != nil {
		picked = slices.DeleteFunc(picked, func(p Product) bool { return p.NmID == current.NmID })
	}
	if b.Props["sort"] == "new" {
		slices.SortStableFunc(picked, func(a, b Product) int { return b.AddedAt.Compare(a.AddedAt) })
	}
	total := len(picked)
	if limit, ok := b.Props["limit"].(float64); ok && int(limit) < total {
		picked = picked[:int(limit)]
	}
	showRating, set := b.Props["showRating"].(bool)
	cards := make([]Card, 0, len(picked))
	for _, p := range picked {
		c := Card{NmID: p.NmID, Title: p.Title, Action: Action{Type: "open_product", NmID: p.NmID, Path: ProductPath(p.NmID, p.Title)}}
		if len(p.Photos) > 0 {
			c.Image = &p.Photos[0]
		}
		if (showRating || !set) && p.Rating.Count > 0 {
			c.Rating = &p.Rating
		}
		cards = append(cards, c)
	}
	return cards, total
}

// MediaPath — адрес своей картинки от корня витрины; витрина отдаёт её из wbsite-api.
func MediaPath(file string) string { return "/img/" + file }

// withImage добавляет data[key] = Image своей картинки, если она выбрана.
func withImage(data map[string]any, key string, file any, alt string) map[string]any {
	if f, ok := file.(string); ok && f != "" {
		data[key] = Image{Src: MediaPath(f), Alt: alt}
	}
	return data
}

// reviews — отзывы блока: оценка не ниже minRating, не больше limit (по умолчанию 5),
// имя автора — только при showAuthor (это персональные данные покупателя).
// show = false — продавец выключил показ отзывов на всех товарах.
func reviews(b Block, list []Review) ([]Review, int) {
	minRating, _ := b.Props["minRating"].(float64)
	showAuthor, _ := b.Props["showAuthor"].(bool)
	out := []Review{}
	if show, set := b.Props["show"].(bool); set && !show {
		return out, 0
	}
	for _, r := range list {
		if r.Rating < int(minRating) {
			continue
		}
		if !showAuthor {
			r.Author = ""
		}
		out = append(out, r)
	}
	total, limit := len(out), 5
	if l, ok := b.Props["limit"].(float64); ok {
		limit = int(l)
	}
	return out[:min(limit, total)], total
}

// Contact — контакт магазина в подвале: подпись и готовая ссылка.
type Contact struct {
	Kind  string `json:"kind"` // phone, whatsapp, telegram
	Label string `json:"label"`
	Href  string `json:"href"`
}

// contacts — ссылки tel:, wa.me и t.me из полей подвала; пустые поля пропускаются.
func contacts(p map[string]any) []Contact {
	out := []Contact{}
	digits := func(s string) string {
		return strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, s)
	}
	if v, _ := p["phone"].(string); v != "" {
		out = append(out, Contact{Kind: "phone", Label: v, Href: "tel:+" + digits(v)})
	}
	if v, _ := p["whatsapp"].(string); v != "" {
		out = append(out, Contact{Kind: "whatsapp", Label: "WhatsApp", Href: "https://wa.me/" + digits(v)})
	}
	if v, _ := p["telegram"].(string); v != "" {
		name := strings.TrimPrefix(v, "@")
		out = append(out, Contact{Kind: "telegram", Label: "@" + name, Href: "https://t.me/" + name})
	}
	return out
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// excerpt — начало текста не длиннее max символов, по границе слова.
func excerpt(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	cut := string([]rune(s)[:max])
	if i := strings.LastIndex(cut, " "); i > 0 {
		cut = cut[:i]
	}
	return cut + "…"
}
