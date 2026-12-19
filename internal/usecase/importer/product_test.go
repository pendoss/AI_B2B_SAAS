package importer

// Преобразование карточки WB в товар: чистая функция, проверяется без базы и сети.

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/gateway/wb"
)

func sampleCard() wb.Card {
	return wb.Card{
		NmID: 101, ImtID: 7, SubjectName: "Куртки", VendorCode: "K-1", Brand: "Север", Title: "Куртка зимняя",
		Description: "Теплая",
		Photos:      []wb.Photo{{Big: "https://cdn/1.webp"}, {}, {C246x328: "https://cdn/3.webp"}},
		Characteristics: []wb.Characteristic{
			{ID: 1, Name: "Цвет", Value: json.RawMessage(`["синий"]`)},
		},
		UpdatedAt: time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC),
	}
}

func TestToProduct(t *testing.T) {
	ws, conn := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	p, err := toProduct(sampleCard(), ws, conn)
	if err != nil {
		t.Fatal(err)
	}
	if p.WorkspaceID != ws || p.ConnectionID != conn || p.ExternalID != 101 || p.GroupID != 7 ||
		p.Title != "Куртка зимняя" || p.Brand != "Север" || p.VendorCode != "K-1" || p.Subject != "Куртки" ||
		p.Description != "Теплая" || !p.SourceUpdatedAt.Equal(sampleCard().UpdatedAt) || p.ID == uuid.Nil {
		t.Fatalf("product = %+v", p)
	}
	// Фото без ссылок пропускаются, порядок WB сохраняется.
	if len(p.PhotoURLs) != 2 || p.PhotoURLs[0] != "https://cdn/1.webp" || p.PhotoURLs[1] != "https://cdn/3.webp" {
		t.Fatalf("photos = %v", p.PhotoURLs)
	}
	if string(p.Characteristics) != `[{"id":1,"name":"Цвет","value":["синий"]}]` {
		t.Fatalf("characteristics = %s", p.Characteristics)
	}
	if len(p.SourceHash) != 32 {
		t.Fatalf("hash len = %d", len(p.SourceHash))
	}
}

func TestToProductEdgeCases(t *testing.T) {
	ws, conn := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())

	t.Run("карточка без nmID отклоняется", func(t *testing.T) {
		c := sampleCard()
		c.NmID = 0
		if _, err := toProduct(c, ws, conn); err == nil {
			t.Fatal("ожидалась ошибка")
		}
	})
	t.Run("пустое название заменяется предметом", func(t *testing.T) {
		c := sampleCard()
		c.Title = ""
		p, err := toProduct(c, ws, conn)
		if err != nil || p.Title != "Куртки" {
			t.Fatalf("title = %q, err = %v", p.Title, err)
		}
	})
	t.Run("нет характеристик и фото: пустые списки, а не null", func(t *testing.T) {
		c := sampleCard()
		c.Characteristics, c.Photos = nil, nil
		p, err := toProduct(c, ws, conn)
		if err != nil || string(p.Characteristics) != "[]" || p.PhotoURLs == nil || len(p.PhotoURLs) != 0 {
			t.Fatalf("chars = %s, photos = %#v, err = %v", p.Characteristics, p.PhotoURLs, err)
		}
	})
}

// По хешу импорт решает, переписывать ли товар: одинаковая карточка дает одинаковый
// хеш, любое изменение содержимого его меняет.
func TestSourceHash(t *testing.T) {
	ws, conn := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	hash := func(c wb.Card) []byte {
		t.Helper()
		p, err := toProduct(c, ws, conn)
		if err != nil {
			t.Fatal(err)
		}
		return p.SourceHash
	}
	base := hash(sampleCard())
	if !bytes.Equal(base, hash(sampleCard())) {
		t.Fatal("хеш одной и той же карточки должен совпадать")
	}
	// Хеш не зависит от продавца: он описывает содержимое карточки.
	other, _ := toProduct(sampleCard(), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()))
	if !bytes.Equal(base, other.SourceHash) {
		t.Fatal("хеш не должен зависеть от пространства")
	}
	changes := map[string]func(*wb.Card){
		"название":       func(c *wb.Card) { c.Title = "Куртка" },
		"описание":       func(c *wb.Card) { c.Description = "Очень теплая" },
		"бренд":          func(c *wb.Card) { c.Brand = "Юг" },
		"артикул":        func(c *wb.Card) { c.VendorCode = "K-2" },
		"порядок фото":   func(c *wb.Card) { c.Photos[0], c.Photos[2] = c.Photos[2], c.Photos[0] },
		"удалено фото":   func(c *wb.Card) { c.Photos = c.Photos[:1] },
		"характеристика": func(c *wb.Card) { c.Characteristics[0].Value = json.RawMessage(`["красный"]`) },
		"дата изменения": func(c *wb.Card) { c.UpdatedAt = c.UpdatedAt.Add(time.Hour) },
	}
	for name, change := range changes {
		c := sampleCard()
		change(&c)
		if bytes.Equal(base, hash(c)) {
			t.Errorf("%s: хеш не изменился", name)
		}
	}
}
