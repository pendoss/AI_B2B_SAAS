package auth

import "strings"

// OriginMatcher — проверка Origin для RequireOrigin по тем же правилам, что у
// платформенного CORS: список из CORS_ORIGINS
// (шаблон вида https://*.larek.tech), без него — larek.tech, *.larek.tech и localhost.
func OriginMatcher(list string) func(string) bool {
	type pattern struct{ prefix, suffix string }
	var exact []string
	var wild []pattern
	for _, o := range strings.Split(list, ",") {
		o = strings.TrimSpace(o)
		if o == "" {
			continue
		}
		if i := strings.Index(o, "*."); i >= 0 {
			wild = append(wild, pattern{prefix: o[:i], suffix: o[i+1:]})
		} else {
			exact = append(exact, o)
		}
	}
	if len(exact) == 0 && len(wild) == 0 {
		exact = []string{"https://larek.tech"}
		wild = []pattern{{"https://", ".larek.tech"}, {"http://localhost:", ""}, {"http://127.0.0.1:", ""}}
	}
	return func(origin string) bool {
		for _, e := range exact {
			if origin == e {
				return true
			}
		}
		for _, w := range wild {
			if strings.HasPrefix(origin, w.prefix) && strings.HasSuffix(origin, w.suffix) {
				return true
			}
		}
		return false
	}
}
