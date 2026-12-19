package wb

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// CardsCursor — курсор пагинации cards/list. Нулевое значение — первая страница.
type CardsCursor struct {
	UpdatedAt string `json:"updatedAt,omitempty"`
	NmID      int64  `json:"nmID,omitempty"`
}

// Photo — ссылки на одно фото карточки. Поля в документации WB не описаны;
// набор взят из ответов API, лишние поля игнорируются.
type Photo struct {
	Big      string `json:"big"`
	HQ       string `json:"hq"`
	C516x688 string `json:"c516x688"`
	C246x328 string `json:"c246x328"`
	Square   string `json:"square"`
	TM       string `json:"tm"`
}

// Best — ссылка для показа и зеркала в S3: big (900×1200).
// hq (1800×2400) WB присылает для каждого фото, но у старых фото файла нет — CDN отвечает 404
// (13.11, тестовый магазин: hq — 404 у 374 фото из 576, big — 200 у всех).
func (p Photo) Best() string {
	for _, u := range []string{p.Big, p.C516x688, p.HQ, p.C246x328, p.Square, p.TM} {
		if u != "" {
			return u
		}
	}
	return ""
}

type Characteristic struct {
	ID    int64           `json:"id"`
	Name  string          `json:"name"`
	Value json.RawMessage `json:"value"` // массив строк или чисел — сохраняем как есть
}

type Card struct {
	NmID            int64            `json:"nmID"`
	ImtID           int64            `json:"imtID"`
	SubjectName     string           `json:"subjectName"`
	VendorCode      string           `json:"vendorCode"`
	Brand           string           `json:"brand"`
	Title           string           `json:"title"`
	Description     string           `json:"description"`
	Photos          []Photo          `json:"photos"`
	Characteristics []Characteristic `json:"characteristics"`
	CreatedAt       time.Time        `json:"createdAt"`
	UpdatedAt       time.Time        `json:"updatedAt"`
}

// CardsPage — одна страница карточек и курсор следующей. Done — страниц больше нет.
type CardsPage struct {
	Cards []Card
	Next  CardsCursor
	Done  bool
	Raw   []byte // сырой ответ для S3-архива импорта
}

const CardsPageLimit = 100

// ListCards возвращает страницу карточек после курсора (включая карточки без фото).
func (c *Client) ListCards(ctx context.Context, after CardsCursor) (CardsPage, error) {
	type cursor struct {
		Limit     int    `json:"limit"`
		UpdatedAt string `json:"updatedAt,omitempty"`
		NmID      int64  `json:"nmID,omitempty"`
	}
	body := map[string]any{"settings": map[string]any{
		"cursor": cursor{Limit: CardsPageLimit, UpdatedAt: after.UpdatedAt, NmID: after.NmID},
		"filter": map[string]any{"withPhoto": -1},
	}}
	var raw json.RawMessage
	if err := c.do(ctx, APIContent, http.MethodPost, "/content/v2/get/cards/list", body, &raw); err != nil {
		return CardsPage{}, err
	}
	var r struct {
		Cards  []Card `json:"cards"`
		Cursor struct {
			UpdatedAt string `json:"updatedAt"`
			NmID      int64  `json:"nmID"`
			Total     int    `json:"total"`
		} `json:"cursor"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return CardsPage{}, err
	}
	return CardsPage{
		Cards: r.Cards,
		Next:  CardsCursor{UpdatedAt: r.Cursor.UpdatedAt, NmID: r.Cursor.NmID},
		Done:  r.Cursor.Total < CardsPageLimit,
		Raw:   raw,
	}, nil
}
