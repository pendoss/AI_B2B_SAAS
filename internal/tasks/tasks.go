// Package tasks — фоновые задачи как объекты (паттерн «Команда»): вид задачи и её
// аргументы объявлены в одном типе. Постановщик (session) и исполнитель
// (cmd/worker/jobs) используют один и тот же тип, поэтому имя задачи или поле
// аргументов нельзя разойтись незаметно — это проверяет компилятор.
package tasks

import "github.com/google/uuid"

// Task — задача воркера. Значение сериализуется в jobs.args как JSON.
type Task interface {
	Kind() string
}

// ImportCards — импорт всех карточек подключения WB.
type ImportCards struct {
	ConnectionID uuid.UUID `json:"connectionId"`
	SkipReviews  bool      `json:"skipReviews,omitempty"` // продавец обновляет только карточки
}

func (ImportCards) Kind() string { return "import_cards" }

// UniqueKey — пока импорт подключения в очереди или идёт, второй не ставится.
func (t ImportCards) UniqueKey() string { return t.Kind() + ":" + t.ConnectionID.String() }

// ImportReviews — импорт отзывов подключения WB; ставится после импорта карточек:
// отзыв пишется только к уже импортированному товару.
type ImportReviews struct {
	ConnectionID uuid.UUID `json:"connectionId"`
}

func (ImportReviews) Kind() string { return "import_reviews" }

func (t ImportReviews) UniqueKey() string { return t.Kind() + ":" + t.ConnectionID.String() }

// PublishSite — публикация сохранённого черновика витрины в новую неизменяемую версию.
type PublishSite struct {
	SiteID uuid.UUID `json:"siteId"`
}

func (PublishSite) Kind() string { return "publish_site" }

// UniqueKey — две публикации одной витрины параллельно не идут.
func (t PublishSite) UniqueKey() string { return t.Kind() + ":" + t.SiteID.String() }
