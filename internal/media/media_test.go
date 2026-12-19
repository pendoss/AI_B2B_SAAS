package media

import (
	"strings"
	"testing"
)

func TestDetect(t *testing.T) {
	cases := []struct {
		name string
		data string
		ext  string
		ok   bool
	}{
		{"png", "\x89PNG\r\n\x1a\nrest", "png", true},
		{"jpeg", "\xFF\xD8\xFF\xE0rest", "jpg", true},
		{"webp", "RIFF\x00\x00\x00\x00WEBPVP8 ", "webp", true},
		{"svg — нельзя", `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`, "", false},
		{"gif", "GIF89a", "", false},
		{"riff не webp", "RIFF\x00\x00\x00\x00WAVE", "", false},
		{"короткий", "RI", "", false},
		{"пусто", "", "", false},
	}
	for _, c := range cases {
		f, ok := Detect([]byte(c.data))
		if ok != c.ok || f.Ext != c.ext {
			t.Errorf("%s: %+v %v", c.name, f, ok)
		}
	}
}

func TestFileAndPattern(t *testing.T) {
	name := File([]byte("x"), Format{"png", "image/png"})
	if name != "2d711642b726b04401627ca9fbac32f5c8530fb1903cc4db02258717921a4881.png" || !FilePattern.MatchString(name) || Mime(name) != "image/png" {
		t.Fatalf("file = %s", name)
	}
	for _, bad := range []string{"../etc/passwd", strings.Repeat("a", 64) + ".svg", strings.Repeat("A", 64) + ".png", "x.png", strings.Repeat("a", 64) + ".png/../x"} {
		if FilePattern.MatchString(bad) {
			t.Errorf("пропущено %q", bad)
		}
	}
	if Mime(strings.Repeat("a", 64)+".jpg") != "image/jpeg" || Mime(strings.Repeat("a", 64)+".webp") != "image/webp" {
		t.Fatal("mime")
	}
	if MaxBytes[Logo] != 2<<20 || MaxBytes[Banner] != 5<<20 {
		t.Fatal("limits")
	}
}
