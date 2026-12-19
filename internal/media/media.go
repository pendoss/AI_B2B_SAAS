// Package media — свои картинки продавца: какой это файл (по сигнатуре, не по имени),
// сколько он может весить и как называется в хранилище. Чистые функции на stdlib.
package media

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"regexp"
)

// Kind — для чего картинка; от этого зависит предельный размер.
type Kind string

const (
	Logo   Kind = "logo"
	Banner Kind = "banner"
)

// MaxBytes — предел размера по назначению.
var MaxBytes = map[Kind]int{Logo: 2 << 20, Banner: 5 << 20}

// Format — распознанный формат. SVG не принимается: в нём может быть скрипт (XSS).
type Format struct {
	Ext  string
	Mime string
}

// Detect — формат по первым байтам файла; ok=false — не PNG, не JPEG и не WebP.
func Detect(data []byte) (Format, bool) {
	switch {
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		return Format{"png", "image/png"}, true
	case bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}):
		return Format{"jpg", "image/jpeg"}, true
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return Format{"webp", "image/webp"}, true
	}
	return Format{}, false
}

// File — имя файла в хранилище и в документах: sha256 содержимого и расширение.
// Одна картинка — один файл, повторная загрузка ничего не дублирует.
func File(data []byte, f Format) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]) + "." + f.Ext
}

// FilePattern — допустимое имя файла: ключ хранилища строится только из него и проверенного UUID.
var FilePattern = regexp.MustCompile(`^[0-9a-f]{64}\.(png|jpg|webp)$`)

// Mime — тип по расширению проверенного имени.
func Mime(file string) string {
	switch file[len(file)-4:] {
	case ".png":
		return "image/png"
	case ".jpg":
		return "image/jpeg"
	}
	return "image/webp"
}
