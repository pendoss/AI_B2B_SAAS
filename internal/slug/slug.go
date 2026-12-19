// Package slug предлагает адрес витрины из названия магазина (БП-2):
// 3–30 символов [a-z0-9-], без дефиса по краям, не из списка зарезервированных.
package slug

import (
	"regexp"
	"strings"
)

var valid = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,28}[a-z0-9]$`)

var reserved = map[string]bool{
	"www": true, "app": true, "api": true, "img": true, "admin": true, "mail": true, "static": true,
	"cdn": true, "larek": true, "wbsite": true, "staging": true, "dev": true, "test": true,
	"demo": true, // демо-магазин (internal/demo)
}

var translit = map[rune]string{
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "e", 'ж': "zh", 'з': "z", 'и': "i",
	'й': "y", 'к': "k", 'л': "l", 'м': "m", 'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t",
	'у': "u", 'ф': "f", 'х': "h", 'ц': "ts", 'ч': "ch", 'ш': "sh", 'щ': "sch", 'ъ': "", 'ы': "y", 'ь': "",
	'э': "e", 'ю': "yu", 'я': "ya",
}

// Valid — подходит ли slug под правила и не зарезервирован ли.
func Valid(s string) bool { return valid.MatchString(s) && !reserved[s] }

// From делает кандидат из произвольного названия; пустая строка — не получилось.
func From(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(name) {
		var part string
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			part = string(r)
		case translit[r] != "" || r == 'ъ' || r == 'ь':
			part = translit[r]
		default:
			if b.Len() > 0 && !dash {
				b.WriteByte('-')
				dash = true
			}
			continue
		}
		if part != "" {
			b.WriteString(part)
			dash = false
		}
	}
	s := strings.Trim(b.String(), "-")
	if len(s) > 30 {
		s = strings.TrimRight(s[:30], "-")
	}
	if len(s) < 3 {
		return ""
	}
	return s
}
