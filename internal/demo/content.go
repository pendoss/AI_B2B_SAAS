package demo

import (
	"fmt"
	"net/url"
	"time"
)

// Наполнение демо: бренд «Demo», вещи для дома. Товары и отзывы ненастоящие; даты
// постоянные — иначе каждый старт считал бы отзывы изменившимися и публиковал витрину.

const shopName = "Demo"

type item struct {
	nm          int64
	title       string
	subject     string
	vendorCode  string
	description string
	specs       [][2]string
	photos      []photo
	reviews     []review
}

type photo struct{ emoji, from, to string }

type review struct {
	rating           int
	text, pros, cons string
	author, answer   string
	date             string // YYYY-MM-DD
	status           string // shown, hidden; "" — продавец не трогал, на витрине виден
	pinned           bool
}

// Порядок на витрине по умолчанию — nmID по убыванию, поэтому первый товар списка
// получает наибольший nmID: витрина начинается с кружек.
var items = []item{
	{
		nm: 9000000106, title: "Кружка керамическая «Утро» 350 мл", subject: "Кружки", vendorCode: "DM-MUG-01",
		description: "Толстостенная кружка из керамики ручной глазуровки. Долго держит тепло, не боится посудомоечной машины и микроволновки.\n\nКаждая кружка немного отличается оттенком глазури — так задумано.",
		specs:       [][2]string{{"Объём", "350 мл"}, {"Материал", "керамика"}, {"Цвет", "терракотовый"}, {"Можно в посудомойку", "да"}},
		photos:      []photo{{"☕", "#e76f51", "#f4a261"}, {"☕", "#f4a261", "#e9c46a"}, {"🍵", "#264653", "#2a9d8f"}},
		reviews: []review{
			{5, "Отличная кружка, держит тепло, глазурь не стирается после посудомойки.", "Толстые стенки", "", "Анна", "Спасибо, Анна! Рады, что понравилась.", "2026-12-10", "shown", true},
			{4, "Хорошая, но чуть меньше, чем ожидала.", "", "Объём ближе к 300 мл", "Мария", "", "2026-12-12", "shown", false},
			{5, "Беру уже третью в подарок — все довольны.", "Красивая коробка", "", "Олег", "", "2026-12-16", "shown", false},
			{2, "Пришла со сколом на ручке.", "", "Упаковка", "Игорь", "Игорь, напишите нам — заменим.", "2026-12-14", "hidden", false},
			{5, "Цвет как на фото, очень уютная.", "", "", "Светлана", "", "2026-12-17", "", false},
		},
	},
	{
		nm: 9000000105, title: "Кружка эмалированная «Поход» 400 мл", subject: "Кружки", vendorCode: "DM-MUG-02",
		description: "Лёгкая эмалированная кружка для дачи и походов: можно ставить на огонь.",
		specs:       [][2]string{{"Объём", "400 мл"}, {"Материал", "сталь, эмаль"}, {"Цвет", "белый"}},
		photos:      []photo{{"🏕️", "#2a9d8f", "#8ab17d"}, {"☕", "#8ab17d", "#e9c46a"}},
		reviews: []review{
			{5, "Брал в поход — ни одного скола за неделю.", "Лёгкая", "", "Дмитрий", "", "2026-11-28", "shown", false},
			{4, "Хорошая, ручка нагревается.", "", "Горячая ручка", "Павел", "", "2026-12-05", "shown", false},
		},
	},
	{
		nm: 9000000104, title: "Плед вязаный 130×170", subject: "Пледы", vendorCode: "DM-PLD-01",
		description: "Мягкий плед крупной вязки из хлопка с акрилом. Не колется, не линяет, стирается при 30°.",
		specs:       [][2]string{{"Размер", "130×170 см"}, {"Состав", "хлопок 70%, акрил 30%"}, {"Цвет", "молочный"}},
		photos:      []photo{{"🧶", "#e9c46a", "#f4a261"}, {"🛋️", "#f1faee", "#a8dadc"}},
		reviews: []review{
			{5, "Очень мягкий и тёплый, вечерами не снимаю.", "Не колется", "", "Екатерина", "Спасибо за отзыв!", "2026-12-08", "shown", true},
			{5, "После стирки как новый.", "", "", "Наталья", "", "2026-12-13", "shown", false},
			{3, "Хороший, но тоньше, чем казался на фото.", "", "Тонкий", "Ирина", "", "2026-12-15", "", false},
		},
	},
	{
		nm: 9000000103, title: "Свеча ароматическая «Хвоя» 200 г", subject: "Свечи", vendorCode: "DM-CND-01",
		description: "Соевая свеча с хлопковым фитилём и ароматом хвои и кедра. Горит около 40 часов.",
		specs:       [][2]string{{"Вес", "200 г"}, {"Воск", "соевый"}, {"Время горения", "40 ч"}, {"Аромат", "хвоя, кедр"}},
		photos:      []photo{{"🕯️", "#264653", "#2a9d8f"}, {"🌲", "#2a9d8f", "#8ab17d"}},
		reviews: []review{
			{5, "Запах как в лесу, не резкий.", "Аромат", "", "Алина", "", "2026-12-11", "shown", false},
			{4, "Горит ровно, но аромат слабоват в большой комнате.", "", "", "Сергей", "", "2026-12-09", "shown", false},
		},
	},
	{
		nm: 9000000102, title: "Свеча ароматическая «Ваниль» 200 г", subject: "Свечи", vendorCode: "DM-CND-02",
		description: "Соевая свеча с тёплым ароматом ванили и тонки. Горит около 40 часов.",
		specs:       [][2]string{{"Вес", "200 г"}, {"Воск", "соевый"}, {"Время горения", "40 ч"}, {"Аромат", "ваниль, тонка"}},
		photos:      []photo{{"🕯️", "#f4a261", "#e76f51"}, {"🍦", "#f1faee", "#f4a261"}},
		reviews: []review{
			{5, "Уютный запах, беру второй раз.", "", "", "Ольга", "", "2026-12-06", "shown", false},
		},
	},
	{
		nm: 9000000101, title: "Подушка декоративная 45×45", subject: "Подушки", vendorCode: "DM-PIL-01",
		description: "Декоративная подушка со съёмным льняным чехлом на молнии. Наполнитель — гипоаллергенное волокно.",
		specs:       [][2]string{{"Размер", "45×45 см"}, {"Чехол", "лён"}, {"Наполнитель", "полиэфирное волокно"}},
		photos:      []photo{{"🛋️", "#a8dadc", "#457b9d"}, {"🧵", "#457b9d", "#1d3557"}},
	},
}

// photoURL — «фото» товара: картинка SVG прямо в адресе (data:), без внешних хостингов.
func photoURL(p photo, n int) string {
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="600" height="800" viewBox="0 0 600 800">`+
		`<defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient></defs>`+
		`<rect width="600" height="800" fill="url(#g)"/><circle cx="300" cy="370" r="200" fill="#fff" fill-opacity=".3"/>`+
		`<text x="300" y="440" font-size="200" text-anchor="middle">%s</text>`+
		`<text x="300" y="730" font-family="system-ui,sans-serif" font-size="30" fill="#fff" text-anchor="middle">Demo · фото %d</text></svg>`,
		p.from, p.to, p.emoji, n)
	return "data:image/svg+xml," + url.PathEscape(svg)
}

func mustDate(s string) time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return t.Add(12 * time.Hour) // полдень UTC: дата одна и та же в любом часовом поясе России
}

// Страницы витрины: конфиг wbsite.page/1 (проверяется blocks.Validate при публикации).
var (
	catalogBlocks = []map[string]any{
		{"id": "header", "type": "header", "v": 1, "props": map[string]any{"showLogo": true, "sticky": true, "links": []any{
			map[string]any{"label": "Каталог", "action": map[string]any{"type": "scroll_to", "blockId": "grid"}},
			map[string]any{"label": "О бренде", "action": map[string]any{"type": "scroll_to", "blockId": "about"}},
		}}},
		{"id": "hero", "type": "banner", "v": 1, "props": map[string]any{
			"heading": "Demo — уютные вещи для дома", "height": "m",
			"subheading": "Это демо-витрина конструктора wbsite: товары и отзывы придуманы для примера.",
			"cta":        map[string]any{"label": "Смотреть товары", "action": map[string]any{"type": "scroll_to", "blockId": "grid"}},
		}},
		{"id": "grid", "type": "product_grid", "v": 1, "props": map[string]any{"heading": "Каталог", "source": map[string]any{"kind": "all_visible"},
			"sort": "manual", "columns": 3, "limit": 24, "showRating": true}},
		{"id": "why", "type": "features", "v": 1, "props": map[string]any{"heading": "Почему Demo", "items": []any{
			map[string]any{"title": "Доставка WB", "text": "Покупка и доставка — на Wildberries, в ваш пункт выдачи за 1–3 дня."},
			map[string]any{"title": "Честные отзывы", "text": "Показываем отзывы покупателей с WB вместе с нашими ответами."},
			map[string]any{"title": "Обмен и возврат", "text": "По правилам Wildberries: 14 дней на возврат."},
		}}},
		{"id": "about", "type": "text", "v": 1, "props": map[string]any{"heading": "О бренде", "align": "start",
			"body": "Demo — небольшая мастерская вещей для дома. Мы делаем то, чем пользуемся сами: кружки, свечи, пледы.\n\nЭту витрину собрали в конструкторе wbsite из карточек Wildberries за несколько минут."}},
		{"id": "footer", "type": "footer", "v": 1, "props": map[string]any{"text": "Demo — демонстрационный магазин wbsite.", "links": []any{}}},
	}
	productBlocks = []map[string]any{
		{"id": "header", "type": "header", "v": 1, "props": map[string]any{"showLogo": true, "sticky": true, "links": []any{}}},
		{"id": "gallery", "type": "product_gallery", "v": 1, "props": map[string]any{"layout": "side", "zoom": true}},
		{"id": "info", "type": "product_info", "v": 1, "props": map[string]any{"showBrand": true, "showVendorCode": true, "showRating": true}},
		{"id": "description", "type": "product_description", "v": 1, "props": map[string]any{"collapsed": false}},
		{"id": "specs", "type": "product_specs", "v": 1, "props": map[string]any{"limit": 20}},
		{"id": "reviews", "type": "reviews", "v": 1, "props": map[string]any{"limit": 6, "showAuthor": true, "layout": "carousel"}},
		{"id": "similar", "type": "product_grid", "v": 1, "props": map[string]any{"heading": "Похожие товары", "source": map[string]any{"kind": "same_subject"},
			"sort": "manual", "columns": 4, "limit": 8, "showRating": true}},
		{"id": "footer", "type": "footer", "v": 1, "props": map[string]any{"text": "Demo — демонстрационный магазин wbsite.", "links": []any{}}},
	}
)
