// Package importer — импорт карточек и отзывов WB в слой данных маркетплейса.
// Пишет только products, media_assets, product_media и reviews; правки продавца не трогает (БП-4),
// новый товар без строки product_overrides скрыт с витрины (К-5).
package importer

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/db"
	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/gateway/wb"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
)

// ErrPermanent — повтор задачи не поможет (токен отозван, пространство удалено).
var ErrPermanent = errors.New("importer: permanent failure")

// DefaultMaxPages — потолок страниц карточек за один заход, если MaxPages не задан:
// 2000 страниц по wb.CardsPageLimit (100) — 200 000 карточек.
const DefaultMaxPages = 2000

// Причины остановки бесконечного импорта, которые видит продавец.
const (
	reasonCursorStuck  = "Wildberries вернул ту же страницу карточек повторно — импорт остановлен"
	reasonTooManyPages = "Слишком много страниц карточек за один импорт — импорт остановлен"
)

type TokenOpener interface {
	Open(ctx context.Context, workspaceID uuid.UUID) (string, error)
}

// Catalog — порт хранилища товаров и прогонов импорта.
// Реализация — repository/catalog.Repo (адаптер к Postgres).
type Catalog interface {
	GetRun(ctx context.Context, id uuid.UUID) (catalog.SyncRun, bool, error)
	StartRun(ctx context.Context, id, connectionID uuid.UUID, kind string) error
	UpsertProduct(ctx context.Context, p catalog.Product, newAssetID func() uuid.UUID) (uuid.UUID, catalog.UpsertResult, error)
	SaveProgress(ctx context.Context, run catalog.SyncRun) error
	ArchiveMissing(ctx context.Context, connectionID uuid.UUID, seen []int64) (int, error)
	FinishRun(ctx context.Context, id uuid.UUID, status string, errMsg string) error
	UpsertReview(ctx context.Context, r catalog.Review) (catalog.UpsertResult, error)
}

var _ Catalog = (*catalog.Repo)(nil)

type CardLister interface {
	ListCards(ctx context.Context, after wb.CardsCursor) (wb.CardsPage, error)
}

type Importer struct {
	DB      *db.DB
	Catalog Catalog
	Tokens  TokenOpener
	// NewWB, NewReviewsWB — фабричные методы клиента WB: в сервисе — wb.Factory.New, в тестах — подделки.
	NewWB        func(token string, sandbox bool) CardLister
	NewReviewsWB func(token string, sandbox bool) ReviewLister
	// MaxPages — сколько страниц карточек импорт проходит за один заход; 0 — DefaultMaxPages.
	MaxPages int
}

type runCursor struct {
	Next wb.CardsCursor `json:"next"`
}

// cardsRun — состояние одного прогона импорта карточек.
type cardsRun struct {
	run          catalog.SyncRun
	cursor       runCursor
	resumed      bool    // прогон продолжен после сбоя
	seen         []int64 // nmID, встреченные в этом заходе
	workspaceID  uuid.UUID
	connectionID uuid.UUID
}

// ImportCards проходит все карточки подключения. runID = id задачи: при повторе
// после сбоя импорт продолжается с сохранённого курсора.
func (im *Importer) ImportCards(ctx context.Context, runID, workspaceID, connectionID uuid.UUID) error {
	r, err := im.startOrResume(ctx, runID, workspaceID, connectionID)
	if err != nil {
		return err
	}
	client, err := openClient(ctx, im.Tokens, workspaceID, im.NewWB)
	if err != nil {
		return im.giveUp(ctx, runID, reasonToken, err)
	}
	for n := 1; ; n++ {
		after := r.cursor.Next
		page, err := client.ListCards(ctx, after)
		if err != nil {
			return im.listFailed(ctx, runID, err)
		}
		if err := im.savePage(ctx, r, page); err != nil {
			return err
		}
		if page.Done {
			break
		}
		if reason := im.endless(page, after, n); reason != "" {
			return im.giveUp(ctx, runID, reason, errors.New(reason))
		}
	}
	// Архивировать пропавшие с WB можно, только если прошли все страницы за один заход.
	if !r.resumed {
		if err := im.archiveMissing(ctx, r); err != nil {
			return err
		}
	}
	return im.Catalog.FinishRun(ctx, runID, "done", "")
}

// Abandon закрывает прогон, который задача уже не продолжит (попытки кончились):
// иначе он навсегда остаётся running и кабинет показывает «идёт импорт».
// Прогон, закрытый раньше (done или failed со своей причиной), не трогается.
func (im *Importer) Abandon(ctx context.Context, runID uuid.UUID) error {
	run, found, err := im.Catalog.GetRun(ctx, runID)
	if err != nil || !found || run.Status != "running" {
		return err
	}
	what := "карточки"
	if run.Kind == "reviews" {
		what = "отзывы"
	}
	return im.Catalog.FinishRun(ctx, runID, "failed", "Не удалось получить "+what+" с Wildberries")
}

// reasonToken — сохранённый токен не открылся или истёк: поможет только новый вход.
const reasonToken = "Токен Wildberries не действует — войдите с новым"

// openClient расшифровывает токен пространства и создаёт клиента WB фабрикой newWB.
func openClient[C any](ctx context.Context, tokens TokenOpener, workspaceID uuid.UUID, newWB func(string, bool) C) (C, error) {
	var zero C
	raw, err := tokens.Open(ctx, workspaceID)
	if err != nil {
		return zero, fmt.Errorf("%w: open token: %v", ErrPermanent, err)
	}
	claims, err := wb.ParseToken(raw, timeNow())
	if err != nil {
		return zero, fmt.Errorf("%w: token: %v", ErrPermanent, err)
	}
	return newWB(raw, claims.Sandbox), nil
}

// startOrResume продолжает прогон с сохранённого курсора или начинает новый.
func (im *Importer) startOrResume(ctx context.Context, runID, workspaceID, connectionID uuid.UUID) (*cardsRun, error) {
	r := &cardsRun{workspaceID: workspaceID, connectionID: connectionID}
	var err error
	r.run, r.resumed, err = im.resumeRun(ctx, runID, connectionID, "cards", &r.cursor)
	return r, err
}

// resumeRun: прогон runID уже есть — курсор читается в cursor (resumed = true), иначе начинается новый.
func (im *Importer) resumeRun(ctx context.Context, runID, connectionID uuid.UUID, kind string, cursor any) (catalog.SyncRun, bool, error) {
	run, found, err := im.Catalog.GetRun(ctx, runID)
	if err != nil {
		return catalog.SyncRun{}, false, err
	}
	if found {
		_ = json.Unmarshal(run.Cursor, cursor)
		return run, true, nil
	}
	if err := im.Catalog.StartRun(ctx, runID, connectionID, kind); err != nil {
		return catalog.SyncRun{}, false, err
	}
	return catalog.SyncRun{ID: runID, Kind: kind, Status: "running"}, false, nil
}

// listFailed: отказ в доступе — прогон завершается навсегда; остальное — повтор задачи
// продолжит с сохранённого курсора.
func (im *Importer) listFailed(ctx context.Context, runID uuid.UUID, err error) error {
	if errors.Is(err, wb.ErrUnauthorized) || errors.Is(err, wb.ErrForbidden) {
		return im.giveUp(ctx, runID, "Wildberries отклонил токен", err)
	}
	return err
}

// endless — причина остановки, если страницы не кончаются: WB вернул курсор, с которым
// его спросили, или пройден потолок страниц за заход. "" — можно идти дальше.
func (im *Importer) endless(page wb.CardsPage, after wb.CardsCursor, n int) string {
	switch {
	case page.Next == after:
		return reasonCursorStuck
	case n >= cmp.Or(im.MaxPages, DefaultMaxPages):
		return reasonTooManyPages
	}
	return ""
}

// giveUp закрывает прогон с причиной для продавца; повтор задачи не поможет.
func (im *Importer) giveUp(ctx context.Context, runID uuid.UUID, reason string, cause error) error {
	_ = im.Catalog.FinishRun(ctx, runID, "failed", reason)
	return fmt.Errorf("%w: %v", ErrPermanent, cause)
}

// savePage в одной транзакции пишет карточки страницы, счётчики и курсор следующей.
func (im *Importer) savePage(ctx context.Context, r *cardsRun, page wb.CardsPage) error {
	return im.DB.Do(ctx, func(ctx context.Context) error {
		for _, card := range page.Cards {
			r.seen = append(r.seen, card.NmID)
			if err := im.saveCard(ctx, r, card); err != nil {
				return err
			}
		}
		r.cursor.Next = page.Next
		r.run.Cursor, _ = json.Marshal(r.cursor)
		return im.Catalog.SaveProgress(ctx, r.run)
	})
}

// saveCard: битая карточка считается в failed и пропускается, ошибка базы прерывает страницу.
func (im *Importer) saveCard(ctx context.Context, r *cardsRun, card wb.Card) error {
	p, err := toProduct(card, r.workspaceID, r.connectionID)
	if err != nil {
		r.run.Failed++
		log.L().Warn(ctx, "import card", "nm_id", card.NmID, "err", err)
		return nil
	}
	_, res, err := im.Catalog.UpsertProduct(ctx, p, mustV7)
	if err != nil {
		return err
	}
	switch res {
	case catalog.Added:
		r.run.Added++
	case catalog.Updated:
		r.run.Updated++
	}
	return nil
}

func (im *Importer) archiveMissing(ctx context.Context, r *cardsRun) error {
	n, err := im.Catalog.ArchiveMissing(ctx, r.connectionID, r.seen)
	if err != nil {
		return err
	}
	r.run.Archived = n
	return im.Catalog.SaveProgress(ctx, r.run)
}

func toProduct(c wb.Card, workspaceID, connectionID uuid.UUID) (catalog.Product, error) {
	if c.NmID == 0 {
		return catalog.Product{}, errors.New("card without nmID")
	}
	chars, err := json.Marshal(c.Characteristics)
	if err != nil {
		return catalog.Product{}, err
	}
	if string(chars) == "null" {
		chars = []byte("[]")
	}
	urls := make([]string, 0, len(c.Photos))
	for _, ph := range c.Photos {
		if u := ph.Best(); u != "" {
			urls = append(urls, u)
		}
	}
	src, _ := json.Marshal(struct {
		C    wb.Card
		URLs []string
	}{c, urls})
	h := sha256.Sum256(src)
	title := c.Title
	if title == "" {
		title = c.SubjectName
	}
	return catalog.Product{
		ID: mustV7(), WorkspaceID: workspaceID, ConnectionID: connectionID,
		ExternalID: c.NmID, GroupID: c.ImtID, VendorCode: c.VendorCode, Title: title, Brand: c.Brand,
		Subject: c.SubjectName, Description: c.Description, Characteristics: chars,
		SourceUpdatedAt: c.UpdatedAt, SourceHash: h[:], PhotoURLs: urls,
	}, nil
}

func mustV7() uuid.UUID {
	id, err := uuid.NewV7()
	if err != nil {
		panic(err)
	}
	return id
}
