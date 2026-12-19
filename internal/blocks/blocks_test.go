package blocks

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func parse(t *testing.T, raw string) []Block {
	t.Helper()
	var b []Block
	if err := json.Unmarshal([]byte(raw), &b); err != nil {
		t.Fatal(err)
	}
	return b
}

// Страницы по умолчанию, которые создаёт вход (session.defaultCatalogBlocks / defaultProductBlocks).
const (
	catalogPage = `[
		{"id":"header","type":"header","v":1,"props":{"showLogo":true,"sticky":true}},
		{"id":"grid","type":"product_grid","v":1,"props":{"source":{"kind":"all_visible"},"sort":"manual","columns":4,"limit":100,"showRating":true}},
		{"id":"footer","type":"footer","v":1,"props":{"links":[]}}]`
	productPage = `[
		{"id":"header","type":"header","v":1,"props":{"showLogo":true,"sticky":true}},
		{"id":"gallery","type":"product_gallery","v":1,"props":{"layout":"side","thumbs":"left","zoom":true}},
		{"id":"info","type":"product_info","v":1,"props":{"showBrand":true,"showVendorCode":false,"showRating":true}},
		{"id":"description","type":"product_description","v":1,"props":{"collapsed":false}},
		{"id":"specs","type":"product_specs","v":1,"props":{"limit":20}},
		{"id":"reviews","type":"reviews","v":1,"props":{"limit":5,"showAuthor":false,"layout":"list"}},
		{"id":"footer","type":"footer","v":1,"props":{"links":[]}}]`
)

func TestDefaultPagesAreValid(t *testing.T) {
	if errs := Validate("catalog", parse(t, catalogPage)); len(errs) > 0 {
		t.Fatalf("catalog: %v", errs)
	}
	if errs := Validate("product", parse(t, productPage)); len(errs) > 0 {
		t.Fatalf("product: %v", errs)
	}
}

func TestValidateErrors(t *testing.T) {
	// want: "блок.поле|фрагмент текста"; у ошибок страницы целиком блок и поле пустые.
	cases := []struct {
		name, kind, blocks string
		want               []string
	}{
		{"неизвестный тип и версия", "catalog", `[{"id":"x","type":"carousel","v":1,"props":{}},{"id":"t","type":"text","v":2,"props":{}}]`,
			[]string{"x|Неизвестный тип", "t|Версия блока 2"}},
		{"id", "catalog", `[{"id":"Hero!","type":"text","v":1,"props":{}},{"id":"a","type":"text","v":1,"props":{}},{"id":"a","type":"text","v":1,"props":{}}]`,
			[]string{"Hero!|Блок 1: id", "a|Два блока с одинаковым id"}},
		{"блок не для этой страницы", "catalog", `[{"id":"g","type":"product_gallery","v":1,"props":{}}]`,
			[]string{"g|«Галерея товара» нельзя"}},
		{"на странице товара обязателен product_info, галерея одна", "product",
			`[{"id":"g1","type":"product_gallery","v":1,"props":{}},{"id":"g2","type":"product_gallery","v":1,"props":{}}]`,
			[]string{"|«Галерея товара» может быть на странице только один раз", "|нужен блок «О товаре и кнопка WB»"}},
		{"поля", "catalog", `[{"id":"b","type":"banner","v":1,"props":{"heading":"` + strings.Repeat("я", 81) + `","height":"xl","color":"red"}},
			{"id":"g","type":"product_grid","v":1,"props":{"columns":6,"limit":10.5,"showRating":"yes"}}]`,
			[]string{"b.heading|Не длиннее 80", "b.height|Недопустимое", "b.color|Неизвестное поле",
				"g.columns|от 2 до 5", "g.limit|Целое число", "g.showRating|да или нет"}},
		{"источник товаров", "catalog", `[{"id":"a","type":"product_grid","v":1,"props":{"source":{"kind":"manual"}}},
			{"id":"b","type":"product_grid","v":1,"props":{"source":{"kind":"manual","nmIds":[1,1]}}},
			{"id":"c","type":"product_grid","v":1,"props":{"source":{"kind":"filter"}}}]`,
			[]string{"a.source|Выберите товары", "b.source|Неверный список", "c.source|Недопустимое"}},
		{"вид отзывов", "product", `[{"id":"i","type":"product_info","v":1,"props":{}},{"id":"r","type":"reviews","v":1,"props":{"layout":"grid"}}]`,
			[]string{"r.layout|Недопустимое"}},
		{"ссылки подвала", "catalog", `[{"id":"f","type":"footer","v":1,"props":{"links":[{"label":"Блог","action":{"type":"open_url","url":"http://x.ru"}}]}}]`,
			[]string{"f.links|адрес должен начинаться с https://"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			errs := Validate(c.kind, parse(t, c.blocks))
			if len(errs) != len(c.want) {
				t.Fatalf("got %v, want %q", errs, c.want)
			}
			for _, w := range c.want {
				key, frag, _ := strings.Cut(w, "|")
				found := false
				for _, e := range errs {
					if strings.Trim(e.BlockID+"."+e.Field, ".") == key && strings.Contains(e.Message, frag) {
						found = true
					}
				}
				if !found {
					t.Errorf("нет ошибки %q в %v", w, errs)
				}
			}
		})
	}
}

func TestValidMaxPage(t *testing.T) {
	var b strings.Builder
	b.WriteString("[")
	for i := 0; i < MaxBlocks+1; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, `{"id":"t%d","type":"text","v":1,"props":{"body":"x"}}`, i)
	}
	b.WriteString("]")
	errs := Validate("catalog", parse(t, b.String()))
	if len(errs) != 1 || !strings.Contains(errs[0].Message, "больше 30 блоков") {
		t.Fatalf("errs = %v", errs)
	}
}

func TestNmIDs(t *testing.T) {
	got := NmIDs(parse(t, `[{"id":"a","type":"product_grid","v":1,"props":{"source":{"kind":"manual","nmIds":[5,7]}}},
		{"id":"b","type":"product_grid","v":1,"props":{"source":{"kind":"all_visible"}}},{"id":"c","type":"text","v":1,"props":{}}]`))
	if len(got) != 2 || got[0] != 5 || got[1] != 7 {
		t.Fatalf("nmIDs = %v", got)
	}
}

// Защитные тесты перед рефакторингом проверки (итерация 2): тексты ошибок и их порядок
// фиксируются через Validate, без обращения к внутренним функциям.

func footerWith(links string) string {
	return `[{"id":"f","type":"footer","v":1,"props":{"links":` + links + `}}]`
}

func gridWith(source string) string {
	return `[{"id":"g","type":"product_grid","v":1,"props":{"source":` + source + `}}]`
}

// oneError — на странице ровно одна ошибка want (или ни одной, если want пустой).
func oneError(t *testing.T, kind, raw, field, want string) {
	t.Helper()
	errs := Validate(kind, parse(t, raw))
	if want == "" {
		if len(errs) != 0 {
			t.Fatalf("ошибок быть не должно: %v", errs)
		}
		return
	}
	if len(errs) != 1 || errs[0].Field != field || errs[0].Message != want {
		t.Fatalf("got %v, want %s: %q", errs, field, want)
	}
}

func TestLinksErrors(t *testing.T) {
	ok := `{"label":"Блог","action":{"type":"open_url","url":"https://x.ru","newTab":true}}`
	long := strings.Repeat("я", 41)
	cases := []struct{ name, links, want string }{
		{"не список", `{}`, "Недопустимое значение"},
		{"больше 8", "[" + strings.TrimSuffix(strings.Repeat(ok+",", 9), ",") + "]", "Не больше 8 ссылок"},
		{"элемент не объект", `["x"]`, "Ссылка 1: недопустимое значение"},
		{"лишнее поле", `[{"label":"a","action":{"type":"open_url","url":"https://x.ru"},"color":"red"}]`, "Ссылка 1: недопустимое значение"},
		{"нет действия", `[{"label":"a","extra":1}]`, "Ссылка 1: недопустимое действие"},
		{"пустая подпись", `[{"label":"","action":{"type":"open_url","url":"https://x.ru"}}]`, "Ссылка 1: подпись от 1 до 40 символов"},
		{"длинная подпись", `[{"label":"` + long + `","action":{"type":"open_url","url":"https://x.ru"}}]`, "Ссылка 1: подпись от 1 до 40 символов"},
		{"подпись не текст", `[{"label":5,"action":{"type":"open_url","url":"https://x.ru"}}]`, "Ссылка 1: подпись от 1 до 40 символов"},
		{"действие не объект", `[{"label":"a","action":"open"}]`, "Ссылка 1: недопустимое действие"},
		{"другой тип действия", `[{"label":"a","action":{"type":"open_product","url":"https://x.ru"}}]`, "Ссылка 1: недопустимое действие"},
		{"лишнее поле действия", `[{"label":"a","action":{"type":"open_url","url":"https://x.ru","newTab":true,"x":1}}]`, "Ссылка 1: недопустимое действие"},
		{"http", `[{"label":"a","action":{"type":"open_url","url":"http://x.ru"}}]`, "Ссылка 1: адрес должен начинаться с https://"},
		{"адрес без хоста", `[{"label":"a","action":{"type":"open_url","url":"https://"}}]`, "Ссылка 1: адрес должен начинаться с https://"},
		{"нет адреса", `[{"label":"a","action":{"type":"open_url"}}]`, "Ссылка 1: адрес должен начинаться с https://"},
		{"newTab не bool", `[{"label":"a","action":{"type":"open_url","url":"https://x.ru","newTab":"yes"}}]`, "Ссылка 1: недопустимое действие"},
		{"ошибка во второй ссылке", "[" + ok + `,{"label":"","action":{"type":"open_url","url":"http://x.ru"}}]`, "Ссылка 2: подпись от 1 до 40 символов"},
		{"пустой список", `[]`, ""},
		{"корректные", "[" + ok + `,{"label":"Доставка","action":{"type":"open_url","url":"https://x.ru/d?a=1"}}]`, ""},
		{"ровно 8", "[" + strings.TrimSuffix(strings.Repeat(ok+",", 8), ",") + "]", ""},
		{"к блоку", `[{"label":"Вверх","action":{"type":"scroll_to","blockId":"f"}}]`, ""},
		{"к блоку без id", `[{"label":"a","action":{"type":"scroll_to"}}]`, "Ссылка 1: недопустимое действие"},
		{"к блоку с лишним", `[{"label":"a","action":{"type":"scroll_to","blockId":"f","url":"https://x.ru"}}]`, "Ссылка 1: недопустимое действие"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { oneError(t, "catalog", footerWith(c.links), "links", c.want) })
	}
}

func TestSourceErrors(t *testing.T) {
	ids := func(n int) string {
		parts := make([]string, n)
		for i := range parts {
			parts[i] = fmt.Sprint(i + 1)
		}
		return "[" + strings.Join(parts, ",") + "]"
	}
	cases := []struct{ name, source, want string }{
		{"не объект", `"all"`, "Недопустимое значение"},
		{"all_visible с лишними полями", `{"kind":"all_visible","nmIds":[1]}`, "Лишние поля"},
		{"manual без списка", `{"kind":"manual"}`, "Выберите товары"},
		{"manual, список не массив", `{"kind":"manual","nmIds":5}`, "Выберите товары"},
		{"manual с лишними полями", `{"kind":"manual","nmIds":[1],"x":1}`, "Выберите товары"},
		{"больше 100", `{"kind":"manual","nmIds":` + ids(101) + `}`, "Не больше 100 товаров"},
		{"нецелый id", `{"kind":"manual","nmIds":[1.5]}`, "Неверный список товаров"},
		{"отрицательный id", `{"kind":"manual","nmIds":[-1]}`, "Неверный список товаров"},
		{"нулевой id", `{"kind":"manual","nmIds":[0]}`, "Неверный список товаров"},
		{"id строкой", `{"kind":"manual","nmIds":["5"]}`, "Неверный список товаров"},
		{"повторный id", `{"kind":"manual","nmIds":[3,4,3]}`, "Неверный список товаров"},
		{"неизвестный вид", `{"kind":"filter"}`, "Недопустимое значение"},
		{"нет вида", `{}`, "Недопустимое значение"},
		{"all_visible", `{"kind":"all_visible"}`, ""},
		{"manual пустой", `{"kind":"manual","nmIds":[]}`, ""},
		{"manual ровно 100", `{"kind":"manual","nmIds":` + ids(100) + `}`, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { oneError(t, "catalog", gridWith(c.source), "source", c.want) })
	}
}

func TestValidateOrder(t *testing.T) {
	render := func(errs Errors) []string {
		out := make([]string, len(errs))
		for i, e := range errs {
			out[i] = e.BlockID + "|" + e.Field + "|" + e.Message
		}
		return out
	}
	t.Run("ошибки блоков по порядку, поля по алфавиту, затем ошибки страницы", func(t *testing.T) {
		raw := `[{"id":"Bad!","type":"text","v":2,"props":{"zeta":1,"body":5,"align":"right"}},
			{"id":"x","type":"carousel","v":1,"props":{"a":1}},
			{"id":"g1","type":"product_gallery","v":1,"props":{"thumbs":"top","layout":"left"}},
			{"id":"g2","type":"product_gallery","v":1,"props":{}},
			{"id":"b","type":"banner","v":1,"props":{}},
			{"id":"g1","type":"header","v":1,"props":{}}]`
		want := []string{
			"Bad!||Блок 1: id должен быть из латиницы, цифр, - и _ (до 32 символов)",
			"Bad!||Версия блока 2 не поддерживается",
			"Bad!|align|Недопустимое значение",
			"Bad!|body|Нужен текст",
			"Bad!|zeta|Неизвестное поле",
			`x||Неизвестный тип блока "carousel"`,
			"g1|layout|Недопустимое значение",
			"g1|thumbs|Недопустимое значение",
			"b||Блок «Баннер» нельзя ставить на эту страницу",
			"g1||Два блока с одинаковым id",
			"||Блок «Галерея товара» может быть на странице только один раз",
			"||На странице нужен блок «О товаре и кнопка WB»",
		}
		got := render(Validate("product", parse(t, raw)))
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Fatalf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
		again := render(Validate("product", parse(t, raw)))
		if strings.Join(again, "\n") != strings.Join(got, "\n") {
			t.Fatalf("порядок меняется между вызовами")
		}
	})
	t.Run("лимит блоков — первая ошибка, затем ошибки блоков", func(t *testing.T) {
		var b strings.Builder
		b.WriteString("[")
		for i := 0; i < MaxBlocks; i++ {
			fmt.Fprintf(&b, `{"id":"t%d","type":"text","v":1,"props":{}},`, i)
		}
		b.WriteString(`{"id":"h1","type":"header","v":1,"props":{}},{"id":"h2","type":"header","v":1,"props":{"sticky":1}}]`)
		got := render(Validate("catalog", parse(t, b.String())))
		want := []string{
			"||На странице больше 30 блоков",
			"h2|sticky|Нужно да или нет",
			"||Блок «Шапка» может быть на странице только один раз",
		}
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Fatalf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	})
}

func TestForeignProducts(t *testing.T) {
	list := parse(t, `[{"id":"a","type":"product_grid","v":1,"props":{"source":{"kind":"manual","nmIds":[5,7]}}},
		{"id":"b","type":"product_grid","v":1,"props":{"source":{"kind":"manual","nmIds":[9,5,7]}}},
		{"id":"c","type":"text","v":1,"props":{}}]`)
	if errs := ForeignProducts(list, nil); errs != nil {
		t.Fatalf("без чужих товаров: %v", errs)
	}
	errs := ForeignProducts(list, []int64{7, 9})
	if len(errs) != 2 || errs[0] != (FieldError{"a", "source", "Этих товаров нет в магазине: [7]"}) ||
		errs[1] != (FieldError{"b", "source", "Этих товаров нет в магазине: [9 7]"}) {
		t.Fatalf("errs = %v", errs)
	}
}

// Новые настройки блоков: кнопка баннера, ссылки шапки к блокам, «Преимущества»,
// контакты подвала, «похожие товары» — одна таблица: страница, блоки, ожидаемые ошибки.
func TestBlockSettings(t *testing.T) {
	cases := []struct {
		name, kind, blocks string
		want               []string // тексты ошибок по порядку
	}{
		{"кнопка баннера к сетке", "catalog", `[{"id":"hero","type":"banner","v":1,"props":{"cta":{"label":"Смотреть","action":{"type":"scroll_to","blockId":"grid"}}}},
			{"id":"grid","type":"product_grid","v":1,"props":{}}]`, nil},
		{"кнопка баннера ведёт в никуда", "catalog", `[{"id":"hero","type":"banner","v":1,"props":{"cta":{"label":"Смотреть","action":{"type":"scroll_to","blockId":"nope"}}}}]`,
			[]string{`Ссылка ведёт на блок "nope", которого нет на странице`}},
		{"кнопка баннера на сайт", "catalog", `[{"id":"hero","type":"banner","v":1,"props":{"cta":{"label":"Блог","action":{"type":"open_url","url":"https://x.ru","newTab":true}}}}]`, nil},
		{"кнопка без подписи", "catalog", `[{"id":"hero","type":"banner","v":1,"props":{"cta":{"label":"","action":{"type":"open_url","url":"https://x.ru"}}}}]`,
			[]string{"подпись от 1 до 40 символов"}},
		{"ссылки шапки к блоку", "catalog", `[{"id":"header","type":"header","v":1,"props":{"links":[{"label":"Товары","action":{"type":"scroll_to","blockId":"grid"}}]}},
			{"id":"grid","type":"product_grid","v":1,"props":{}}]`, nil},
		{"преимущества", "catalog", `[{"id":"why","type":"features","v":1,"props":{"heading":"Почему мы","items":[{"title":"Доставка","text":"1–3 дня"},{"title":"Возврат","text":"14 дней"}]}}]`, nil},
		{"преимущества: пусто", "catalog", `[{"id":"why","type":"features","v":1,"props":{"items":[]}}]`, []string{"От 1 до 4 карточек"}},
		{"преимущества: 5 карточек", "catalog", `[{"id":"why","type":"features","v":1,"props":{"items":[{"title":"a","text":""},{"title":"a","text":""},{"title":"a","text":""},{"title":"a","text":""},{"title":"a","text":""}]}}]`,
			[]string{"От 1 до 4 карточек"}},
		{"преимущества: без заголовка", "catalog", `[{"id":"why","type":"features","v":1,"props":{"items":[{"title":"","text":"x"}]}}]`,
			[]string{"Карточка 1: заголовок до 40 символов и текст до 160"}},
		{"преимущества: лишнее поле", "catalog", `[{"id":"why","type":"features","v":1,"props":{"items":[{"title":"a","text":"b","icon":"x"}]}}]`,
			[]string{"Карточка 1: заголовок до 40 символов и текст до 160"}},
		{"контакты", "catalog", `[{"id":"footer","type":"footer","v":1,"props":{"phone":"+7 (900) 123-45-67","whatsapp":"89001234567","telegram":"@sever_shop"}}]`, nil},
		{"контакты пустые", "catalog", `[{"id":"footer","type":"footer","v":1,"props":{"phone":"","telegram":""}}]`, nil},
		{"контакты неверные", "catalog", `[{"id":"footer","type":"footer","v":1,"props":{"phone":"позвоните","telegram":"@ab","whatsapp":5}}]`,
			[]string{"Телефон: цифры, +, пробелы, скобки и дефисы", "Telegram: имя пользователя, 5–32 латинских буквы, цифры или _", "Номер WhatsApp: цифры, +, пробелы, скобки и дефисы"}},
		{"похожие на странице товара", "product", `[{"id":"info","type":"product_info","v":1,"props":{}},{"id":"more","type":"product_grid","v":1,"props":{"source":{"kind":"same_subject"}}}]`, nil},
		{"похожие на главной", "catalog", `[{"id":"more","type":"product_grid","v":1,"props":{"source":{"kind":"same_subject"}}}]`,
			[]string{"«Похожие товары» — только на странице товара"}},
		{"похожие с лишним полем", "product", `[{"id":"info","type":"product_info","v":1,"props":{}},{"id":"more","type":"product_grid","v":1,"props":{"source":{"kind":"same_subject","nmIds":[1]}}}]`,
			[]string{"Лишние поля"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			errs := Validate(c.kind, parse(t, c.blocks))
			got := []string{}
			for _, e := range errs {
				got = append(got, e.Message)
			}
			if len(got) != len(c.want) {
				t.Fatalf("errors = %q, want %q", got, c.want)
			}
			for i := range got {
				if !strings.HasSuffix(got[i], c.want[i]) {
					t.Fatalf("errors = %q, want %q", got, c.want)
				}
			}
		})
	}
}
