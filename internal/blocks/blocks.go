// Package blocks — каталог блоков страницы wbsite.page/1 и проверка черновика.
//
// Принцип «контракт широкий, редактор узкий»: здесь только поля, которые поддержит
// рендерер MVP. Неизвестный тип, неизвестное поле или значение не того вида —
// ошибка, а не молчаливый пропуск: иначе в базе копятся данные, которые однажды
// начнут менять витрины. Отсутствующее поле — не ошибка: рендерер берёт значение
// по умолчанию. Правила публикации (обязательные тексты, картинки) — отдельно.
package blocks

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// Block — блок конфига страницы (без data).
type Block struct {
	ID    string         `json:"id"`
	Type  string         `json:"type"`
	V     int            `json:"v"`
	Props map[string]any `json:"props"`
}

// FieldError — ошибка в блоке или поле; BlockID пуст у ошибок страницы целиком.
type FieldError struct {
	BlockID string
	Field   string
	Message string
}

// Errors — все ошибки страницы сразу: продавец видит их у блоков, а не по одной.
type Errors []FieldError

func (e Errors) Error() string {
	parts := make([]string, 0, len(e))
	for _, f := range e {
		parts = append(parts, strings.Trim(f.BlockID+"."+f.Field, ".")+": "+f.Message)
	}
	return "blocks: " + strings.Join(parts, "; ")
}

const (
	MaxBlocks = 30
	Version   = 1 // все блоки MVP — v = 1
)

var idPattern = regexp.MustCompile(`^[a-z0-9_-]{1,32}$`)

// Validate проверяет блоки страницы вида kind (catalog, product, custom).
// Порядок ошибок стабильный: лимит блоков, ошибки блоков по порядку, затем лимиты по типам.
func Validate(kind string, list []Block) Errors {
	var errs Errors
	if len(list) > MaxBlocks {
		errs = append(errs, FieldError{Message: fmt.Sprintf("На странице больше %d блоков", MaxBlocks)})
	}
	blockErrs, count := checkBlocks(kind, list)
	errs = append(errs, blockErrs...)
	errs = append(errs, checkTargets(kind, list)...)
	return append(errs, checkCounts(kind, count)...)
}

// checkTargets — ссылки «к блоку» ведут на блок этой страницы; «похожие товары» — только у товара.
func checkTargets(kind string, list []Block) Errors {
	ids := map[string]bool{}
	for _, b := range list {
		ids[b.ID] = true
	}
	var errs Errors
	for _, b := range list {
		for _, target := range ScrollTargets(b) {
			if !ids[target] {
				errs = append(errs, FieldError{BlockID: b.ID, Message: fmt.Sprintf("Ссылка ведёт на блок %q, которого нет на странице", target)})
			}
		}
		if src, _ := b.Props["source"].(map[string]any); src["kind"] == "same_subject" && kind != "product" {
			errs = append(errs, FieldError{BlockID: b.ID, Field: "source", Message: "«Похожие товары» — только на странице товара"})
		}
	}
	return errs
}

// ScrollTargets — блоки, к которым ведут ссылки блока (links и cta с действием scroll_to).
func ScrollTargets(b Block) []string {
	actions := []any{}
	if cta, ok := b.Props["cta"].(map[string]any); ok {
		actions = append(actions, cta["action"])
	}
	if list, ok := b.Props["links"].([]any); ok {
		for _, l := range list {
			if m, ok := l.(map[string]any); ok {
				actions = append(actions, m["action"])
			}
		}
	}
	var out []string
	for _, a := range actions {
		if m, ok := a.(map[string]any); ok && m["type"] == "scroll_to" {
			if id, ok := m["blockId"].(string); ok {
				out = append(out, id)
			}
		}
	}
	return out
}

// checkBlocks — ошибки каждого блока по порядку и сколько на странице блоков каждого типа.
func checkBlocks(kind string, list []Block) (Errors, map[string]int) {
	var errs Errors
	seen := map[string]bool{}
	count := map[string]int{}
	for i, b := range list {
		errs = append(errs, idErrors(i, b.ID, seen)...)
		seen[b.ID] = true
		s, ok := Catalog[b.Type]
		if !ok {
			errs = append(errs, FieldError{BlockID: b.ID, Message: fmt.Sprintf("Неизвестный тип блока %q", b.Type)})
			continue
		}
		count[b.Type]++
		errs = append(errs, blockErrors(kind, b, s)...)
	}
	return errs, count
}

func idErrors(i int, id string, seen map[string]bool) Errors {
	if !idPattern.MatchString(id) {
		return Errors{{BlockID: id, Message: fmt.Sprintf("Блок %d: id должен быть из латиницы, цифр, - и _ (до 32 символов)", i+1)}}
	}
	if seen[id] {
		return Errors{{BlockID: id, Message: "Два блока с одинаковым id"}}
	}
	return nil
}

// blockErrors — версия, страница и поля блока известного типа; поля — по алфавиту.
func blockErrors(kind string, b Block, s Spec) Errors {
	var errs Errors
	if b.V != Version {
		errs = append(errs, FieldError{BlockID: b.ID, Message: fmt.Sprintf("Версия блока %d не поддерживается", b.V)})
	}
	if !s.allowedOn(kind) {
		errs = append(errs, FieldError{BlockID: b.ID, Message: fmt.Sprintf("Блок «%s» нельзя ставить на эту страницу", s.Title)})
	}
	for _, name := range slices.Sorted(maps.Keys(b.Props)) {
		if msg := propError(s, name, b.Props[name]); msg != "" {
			errs = append(errs, FieldError{BlockID: b.ID, Field: name, Message: msg})
		}
	}
	return errs
}

func propError(s Spec, name string, v any) string {
	check, ok := s.Props[name]
	if !ok {
		return "Неизвестное поле"
	}
	return check(v)
}

// checkCounts — лимиты и обязательные блоки страницы; порядок — по типу блока.
func checkCounts(kind string, count map[string]int) Errors {
	var errs Errors
	for _, t := range slices.Sorted(maps.Keys(Catalog)) {
		s := Catalog[t]
		if s.Max > 0 && count[t] > s.Max {
			errs = append(errs, FieldError{Message: fmt.Sprintf("Блок «%s» может быть на странице только один раз", s.Title)})
		}
		if s.RequiredOn == kind && count[t] == 0 {
			errs = append(errs, FieldError{Message: fmt.Sprintf("На странице нужен блок «%s»", s.Title)})
		}
	}
	return errs
}

// NmIDs — товары, выбранные вручную во всех блоках (для проверки, что они из этого магазина).
func NmIDs(list []Block) []int64 {
	var out []int64
	for _, b := range list {
		out = append(out, manualNmIDs(b)...)
	}
	return out
}

// ForeignProducts — ошибки «товаров нет в магазине» у блоков, где выбраны товары из missing.
// Порядок — как блоки на странице, товары — как выбраны в блоке.
func ForeignProducts(list []Block, missing []int64) Errors {
	if len(missing) == 0 {
		return nil
	}
	gone := map[int64]bool{}
	for _, id := range missing {
		gone[id] = true
	}
	var errs Errors
	for _, b := range list {
		var bad []int64
		for _, id := range manualNmIDs(b) {
			if gone[id] {
				bad = append(bad, id)
			}
		}
		if len(bad) > 0 {
			errs = append(errs, FieldError{BlockID: b.ID, Field: "source", Message: fmt.Sprintf("Этих товаров нет в магазине: %v", bad)})
		}
	}
	return errs
}

// manualNmIDs — nmID из source.nmIds блока (у блоков без ручного выбора — пусто).
func manualNmIDs(b Block) []int64 {
	src, _ := b.Props["source"].(map[string]any)
	ids, _ := src["nmIds"].([]any)
	var out []int64
	for _, v := range ids {
		if f, ok := v.(float64); ok {
			out = append(out, int64(f))
		}
	}
	return out
}

// MediaFiles — свои картинки, на которые ссылаются блоки (header.logo, banner.image).
func MediaFiles(list []Block) []string {
	var out []string
	for _, b := range list {
		for _, k := range []string{"logo", "image"} {
			if f, ok := b.Props[k].(string); ok && f != "" {
				out = append(out, f)
			}
		}
	}
	return out
}

// ForeignMedia — ошибки «картинки нет среди ваших» у блоков, где выбраны файлы из missing.
func ForeignMedia(list []Block, missing []string) Errors {
	gone := map[string]bool{}
	for _, f := range missing {
		gone[f] = true
	}
	var errs Errors
	for _, b := range list {
		for _, k := range []string{"logo", "image"} {
			if f, _ := b.Props[k].(string); gone[f] {
				errs = append(errs, FieldError{BlockID: b.ID, Field: k, Message: "Картинки нет среди ваших — загрузите её заново"})
			}
		}
	}
	return errs
}
