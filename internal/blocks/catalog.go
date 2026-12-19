package blocks

import (
	"fmt"
	"math"
	"net/url"
	"regexp"
	"slices"
	"unicode/utf8"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/media"
)

// Spec — тип блока: где разрешён, сколько раз и какие поля props.
type Spec struct {
	Title      string
	Pages      []string // пусто — на всех страницах
	Max        int      // 0 — без ограничения
	RequiredOn string   // вид страницы, где блок обязателен
	Props      map[string]check
}

func (s Spec) allowedOn(kind string) bool { return len(s.Pages) == 0 || slices.Contains(s.Pages, kind) }

// check возвращает текст ошибки для продавца или "" — значение подходит.
type check func(v any) string

// Catalog — блоки MVP по «архитектуре MVP» (27.10), раздел «Каталог блоков MVP».
var Catalog = map[string]Spec{
	"header": {Title: "Шапка", Max: 1, Props: map[string]check{
		"showLogo": boolean, "sticky": boolean, "links": links, "logo": mediaFile,
	}},
	"banner": {Title: "Баннер", Pages: []string{"catalog", "custom"}, Props: map[string]check{
		"heading": text(80), "subheading": text(160), "height": oneOf("s", "m", "l"), "cta": link, "image": mediaFile,
	}},
	"features": {Title: "Преимущества", Pages: []string{"catalog", "product", "custom"}, Props: map[string]check{
		"heading": text(80), "items": features,
	}},
	"text": {Title: "Текст", Props: map[string]check{
		"heading": text(80), "body": text(2000), "align": oneOf("start", "center"),
	}},
	"product_grid": {Title: "Сетка товаров", Pages: []string{"catalog", "product", "custom"}, Props: map[string]check{
		"heading": text(80), "source": source, "sort": oneOf("manual", "new"),
		"columns": intIn(2, 5), "limit": intIn(1, 100), "showRating": boolean,
	}},
	"product_gallery": {Title: "Галерея товара", Pages: []string{"product"}, Max: 1, Props: map[string]check{
		"layout": oneOf("top", "side"), "thumbs": oneOf("left", "bottom"), "zoom": boolean, // layout: лента сверху или фото слева
	}},
	"product_info": {Title: "О товаре и кнопка WB", Pages: []string{"product"}, Max: 1, RequiredOn: "product", Props: map[string]check{
		"showBrand": boolean, "showVendorCode": boolean, "showRating": boolean,
	}},
	"product_description": {Title: "Описание товара", Pages: []string{"product"}, Max: 1, Props: map[string]check{
		"collapsed": boolean,
	}},
	"product_specs": {Title: "Характеристики", Pages: []string{"product"}, Max: 1, Props: map[string]check{
		"limit": intIn(1, 50),
	}},
	"reviews": {Title: "Отзывы", Pages: []string{"product"}, Max: 1, Props: map[string]check{
		"show": boolean, "limit": intIn(1, 20), "minRating": intIn(1, 5), "showAuthor": boolean, "layout": oneOf("list", "carousel"),
	}},
	"footer": {Title: "Подвал", Max: 1, Props: map[string]check{
		"text": text(300), "links": links,
		"phone":    pattern(phoneRe, "Телефон: цифры, +, пробелы, скобки и дефисы"),
		"whatsapp": pattern(phoneRe, "Номер WhatsApp: цифры, +, пробелы, скобки и дефисы"),
		"telegram": pattern(telegramRe, "Telegram: имя пользователя, 5–32 латинских буквы, цифры или _"),
	}},
}

func boolean(v any) string {
	if _, ok := v.(bool); !ok {
		return "Нужно да или нет"
	}
	return ""
}

func text(max int) check {
	return func(v any) string {
		s, ok := v.(string)
		if !ok {
			return "Нужен текст"
		}
		if utf8.RuneCountInString(s) > max {
			return fmt.Sprintf("Не длиннее %d символов", max)
		}
		return ""
	}
}

func oneOf(values ...string) check {
	return func(v any) string {
		if s, ok := v.(string); ok && slices.Contains(values, s) {
			return ""
		}
		return "Недопустимое значение"
	}
}

func intIn(min, max int) check {
	return func(v any) string {
		f, ok := v.(float64) // числа из JSON
		if !ok || f != math.Trunc(f) || f < float64(min) || f > float64(max) {
			return fmt.Sprintf("Целое число от %d до %d", min, max)
		}
		return ""
	}
}

// source — откуда сетка берёт товары: {kind: all_visible} или {kind: manual, nmIds: [...]}.
func source(v any) string {
	m, ok := v.(map[string]any)
	if !ok {
		return "Недопустимое значение"
	}
	switch m["kind"] {
	case "all_visible", "same_subject":
		if len(m) != 1 {
			return "Лишние поля"
		}
		return ""
	case "manual":
		return manualSource(m)
	default:
		return "Недопустимое значение"
	}
}

// manualSource — товары, выбранные вручную: до 100 разных положительных целых nmID.
func manualSource(m map[string]any) string {
	ids, ok := m["nmIds"].([]any)
	if !ok || len(m) != 2 {
		return "Выберите товары"
	}
	if len(ids) > 100 {
		return "Не больше 100 товаров"
	}
	seen := map[float64]bool{}
	for _, id := range ids {
		f, ok := id.(float64)
		if !ok || f <= 0 || f != math.Trunc(f) || seen[f] {
			return "Неверный список товаров"
		}
		seen[f] = true
	}
	return ""
}

// mediaFile — своя загруженная картинка: имя <sha256>.<ext> (есть ли она у продавца — проверяет сохранение).
func mediaFile(v any) string {
	if s, ok := v.(string); ok && media.FilePattern.MatchString(s) {
		return ""
	}
	return "Загрузите картинку заново"
}

// link — одна ссылка-кнопка: {label, action}.
func link(v any) string { return linkError(v) }

// features — карточки «Преимущества»: от 1 до 4 {title, text}.
func features(v any) string {
	list, ok := v.([]any)
	if !ok || len(list) == 0 || len(list) > 4 {
		return "От 1 до 4 карточек"
	}
	for i, item := range list {
		f, ok := item.(map[string]any)
		if !ok || len(f) != 2 || text(40)(f["title"]) != "" || text(160)(f["text"]) != "" || f["title"] == "" {
			return fmt.Sprintf("Карточка %d: заголовок до 40 символов и текст до 160", i+1)
		}
	}
	return ""
}

var (
	phoneRe    = regexp.MustCompile(`^\+?[0-9 ()-]{6,20}$`)
	telegramRe = regexp.MustCompile(`^@?[A-Za-z0-9_]{5,32}$`)
)

// pattern — строка по шаблону; пустая — поле не заполнено (контакт не показывается).
func pattern(re *regexp.Regexp, msg string) check {
	return func(v any) string {
		s, ok := v.(string)
		if !ok || (s != "" && !re.MatchString(s)) {
			return msg
		}
		return ""
	}
}

// links — ссылки шапки и подвала: [{label, action}], не больше 8.
// Ошибка — у первой неверной ссылки.
func links(v any) string {
	list, ok := v.([]any)
	if !ok {
		return "Недопустимое значение"
	}
	if len(list) > 8 {
		return "Не больше 8 ссылок"
	}
	for i, item := range list {
		if msg := linkError(item); msg != "" {
			return fmt.Sprintf("Ссылка %d: %s", i+1, msg)
		}
	}
	return ""
}

// linkError — что не так с одной ссылкой (без номера) или "".
func linkError(item any) string {
	l, ok := item.(map[string]any)
	if !ok || len(l) != 2 {
		return "недопустимое значение"
	}
	if !validLabel(l["label"]) {
		return "подпись от 1 до 40 символов"
	}
	return actionError(l["action"])
}

func validLabel(v any) bool {
	s, ok := v.(string)
	return ok && s != "" && utf8.RuneCountInString(s) <= 40
}

// actionError — действие ссылки: {type: open_url, url: https://…, newTab?: bool} или
// {type: scroll_to, blockId} — к блоку этой же страницы (есть ли он, проверяет Validate).
func actionError(v any) string {
	a, ok := v.(map[string]any)
	if ok && a["type"] == "scroll_to" {
		if id, _ := a["blockId"].(string); len(a) != 2 || !idPattern.MatchString(id) {
			return "недопустимое действие"
		}
		return ""
	}
	if !ok || a["type"] != "open_url" || len(a) > 3 {
		return "недопустимое действие"
	}
	if !httpsURL(a["url"]) {
		return "адрес должен начинаться с https://"
	}
	if nt, ok := a["newTab"]; ok {
		if _, isBool := nt.(bool); !isBool {
			return "недопустимое действие"
		}
	}
	return ""
}

// httpsURL — строка с адресом https:// и хостом.
func httpsURL(v any) bool {
	raw, _ := v.(string)
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Host != ""
}

// accentRe — цвет магазина: любой #rrggbb (pattern SiteTheme.accent в api/schema.yaml).
var accentRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// ValidAccent — подходит ли строка как цвет магазина.
func ValidAccent(s string) bool { return accentRe.MatchString(s) }
