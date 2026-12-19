package auth

import "testing"

// Защитный тест: какие Origin пропускает проверка CSRF при разных CORS_ORIGINS.
func TestOriginMatcher(t *testing.T) {
	for _, tc := range []struct {
		list   string
		origin string
		want   bool
	}{
		// Без списка — larek.tech, его поддомены и локальная разработка.
		{"", "https://larek.tech", true},
		{"", "https://wbsite-admin.larek.tech", true},
		{"", "http://wbsite-admin.larek.tech", false},
		{"", "https://evil.example", false},
		{"", "https://larek.tech.evil.example", false},
		{"", "http://localhost:5173", true},
		{"", "http://127.0.0.1:5173", true},
		{"", "http://localhost", false},
		// Точный список.
		{"https://wbsite-admin.larek.tech", "https://wbsite-admin.larek.tech", true},
		{"https://wbsite-admin.larek.tech", "https://other.larek.tech", false},
		{"https://wbsite-admin.larek.tech", "http://localhost:5173", false},
		{" https://a.example , https://b.example ", "https://b.example", true},
		// Шаблон.
		{"https://*.larek.tech", "https://x.larek.tech", true},
		{"https://*.larek.tech", "https://larek.tech", false},
		{"https://*.larek.tech,http://localhost:5173", "http://localhost:5173", true},
		{",,", "https://larek.tech", true}, // пустые элементы — как пустой список
	} {
		if got := OriginMatcher(tc.list)(tc.origin); got != tc.want {
			t.Errorf("OriginMatcher(%q)(%q) = %v, want %v", tc.list, tc.origin, got, tc.want)
		}
	}
}
