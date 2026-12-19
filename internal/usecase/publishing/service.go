// Package publishing — публикация витрины (ФТ-7): правила, сборка снапшота из сохранённого
// черновика, версии и откат, чтение опубликованного для витрины.
package publishing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/blocks"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
	repo "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/publishing"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/tasks"
)

// Repo — черновик и версии (реализация — repository/publishing.Repo).
type Repo interface {
	Draft(ctx context.Context, workspaceID uuid.UUID) (repo.Draft, error)
	InsertVersion(ctx context.Context, id, siteID uuid.UUID, manifest []byte, docs map[int64][]byte) (int, error)
	Show(ctx context.Context, siteID, versionID uuid.UUID) error
	Versions(ctx context.Context, workspaceID uuid.UUID) ([]repo.Version, error)
	Version(ctx context.Context, workspaceID uuid.UUID, number int) (repo.Version, bool, error)
	Restore(ctx context.Context, workspaceID uuid.UUID, number int) (bool, error)
	Unpublish(ctx context.Context, workspaceID uuid.UUID) (bool, error)
	Published(ctx context.Context, slug string) (uuid.UUID, []byte, bool, error)
	PublishedProduct(ctx context.Context, slug string, nmID int64) (uuid.UUID, []byte, bool, error)
}

// Jobs — постановка задачи (реализация — repository/jobs.Repo).
type Jobs interface {
	EnqueueID(ctx context.Context, kind string, workspaceID uuid.UUID, args any, uniqueKey string) (uuid.UUID, bool, error)
}

// Tx — транзакция (реализация — platform db.DB).
type Tx interface {
	Do(ctx context.Context, fn func(context.Context) error) error
}

var (
	ErrNotFound     = errors.New("publishing: not found")
	ErrNotPublished = errors.New("publishing: site is not published")
	ErrBusy         = errors.New("publishing: try again")
	// ErrNoProducts — страницу товара не на чем показать: ни один товар не отмечен «На витрине».
	ErrNoProducts = errors.New("publishing: no visible products")
	// ErrPermanent — повтор задачи не поможет (правила публикации не выполнены).
	ErrPermanent = errors.New("publishing: permanent")
)

// RuleError — нарушенное правило публикации; Page пуст у правил витрины целиком.
type RuleError struct {
	Page string // catalog, product
	blocks.FieldError
}

// Invalid — все нарушенные правила сразу. Текст — для продавца: он виден в статусе задачи.
type Invalid []RuleError

func (e Invalid) Error() string {
	parts := make([]string, 0, len(e))
	for _, r := range e {
		parts = append(parts, strings.TrimPrefix(pageNames[r.Page]+": "+r.Message, ": "))
	}
	return "Публикация не выполнена: " + strings.Join(parts, "; ")
}

func (Invalid) Is(target error) bool { return target == ErrPermanent }

var pageNames = map[string]string{"catalog": "Главная", "product": "Страница товара"}

type Service struct {
	Tx    Tx
	Repo  Repo
	Jobs  Jobs
	NewID func() uuid.UUID // id версии; по умолчанию UUIDv7
}

// Check — правила публикации, отдельно от проверки черновика: есть видимый товар, обе
// страницы проходят blocks.Validate (там же «О товаре и кнопка WB» на странице товара).
func Check(d repo.Draft) Invalid {
	var errs Invalid
	if len(d.Products) == 0 {
		errs = append(errs, RuleError{FieldError: blocks.FieldError{Message: "Отметьте «На витрине» хотя бы у одного товара"}})
	}
	pages := pagesByKind(d.Pages)
	for _, kind := range []string{"catalog", "product"} {
		p, ok := pages[kind]
		if !ok {
			errs = append(errs, RuleError{Page: kind, FieldError: blocks.FieldError{Message: "Страницы нет"}})
			continue
		}
		list, err := decode(p.Blocks)
		if err != nil {
			errs = append(errs, RuleError{Page: kind, FieldError: blocks.FieldError{Message: "Страница повреждена, сохраните её заново"}})
			continue
		}
		for _, e := range blocks.Validate(kind, list) {
			errs = append(errs, RuleError{Page: kind, FieldError: e})
		}
	}
	return errs
}

// Request проверяет правила и ставит задачу публикации; пока публикация идёт — её же id.
func (s *Service) Request(ctx context.Context, workspaceID uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.Tx.Do(ctx, func(ctx context.Context) error {
		d, err := s.Repo.Draft(ctx, workspaceID)
		if err != nil {
			return err
		}
		if errs := Check(d); len(errs) > 0 {
			return errs
		}
		task := tasks.PublishSite{SiteID: d.Site.ID}
		if id, _, err = s.Jobs.EnqueueID(ctx, task.Kind(), workspaceID, task, task.UniqueKey()); err == nil && id == uuid.Nil {
			err = ErrBusy
		}
		return err
	})
	return id, err
}

// Publish — задача PublishSite: в одной транзакции прочитать черновик и видимые товары,
// собрать манифест и документы товаров, записать версию max + 1 и показать её на витрине.
func (s *Service) Publish(ctx context.Context, workspaceID, siteID uuid.UUID) (number int, err error) {
	err = s.Tx.Do(ctx, func(ctx context.Context) error {
		d, err := s.Repo.Draft(ctx, workspaceID)
		if err != nil {
			return err
		}
		if d.Site.ID != siteID {
			return fmt.Errorf("%w: витрина %s", ErrNotFound, siteID)
		}
		if errs := Check(d); len(errs) > 0 {
			return errs // черновик изменился после постановки задачи
		}
		manifest, docs, err := Snapshot(d)
		if err != nil {
			return err
		}
		id := s.newID()
		if number, err = s.Repo.InsertVersion(ctx, id, siteID, manifest, docs); err != nil {
			return err
		}
		return s.Repo.Show(ctx, siteID, id)
	})
	return number, err
}

func (s *Service) newID() uuid.UUID {
	if s.NewID != nil {
		return s.NewID()
	}
	return uuid.Must(uuid.NewV7())
}

// Manifest — то, что витрина читает по адресу магазина; тема и название — только здесь.
type Manifest struct {
	Schema   string          `json:"schema"`
	Shop     ShopInfo        `json:"shop"`
	Theme    json.RawMessage `json:"theme"`
	Catalog  blocks.Doc      `json:"catalog"`
	Products []Summary       `json:"products"`
}

type ShopInfo struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

type Summary struct {
	NmID  int64  `json:"nmId"`
	Title string `json:"title"`
	Path  string `json:"path"`
}

const ManifestSchema = "wbsite.site/1"

// Snapshot — манифест версии и документ страницы каждого видимого товара (по шаблону).
// Чистая функция: черновик уже проверен Check.
func Snapshot(d repo.Draft) ([]byte, map[int64][]byte, error) {
	shop := blocks.Shop{Slug: d.Site.Slug, Title: d.Site.Title}
	pages := pagesByKind(d.Pages)
	catalogBlocks, err := decode(pages["catalog"].Blocks)
	if err != nil {
		return nil, nil, err
	}
	productBlocks, err := decode(pages["product"].Blocks)
	if err != nil {
		return nil, nil, err
	}
	products := make([]blocks.Product, 0, len(d.Products))
	m := Manifest{Schema: ManifestSchema, Shop: ShopInfo{Slug: shop.Slug, Title: shop.Title}, Theme: theme(d.Site.Theme),
		Products: make([]Summary, 0, len(d.Products))}
	for _, p := range d.Products {
		products = append(products, product(p))
		m.Products = append(m.Products, Summary{NmID: p.NmID, Title: p.Title, Path: blocks.ProductPath(p.NmID, p.Title)})
	}
	m.Catalog = blocks.CatalogDoc(shop, pages["catalog"].Title, catalogBlocks, products)
	docs := make(map[int64][]byte, len(products))
	for _, p := range products {
		if docs[p.NmID], err = json.Marshal(blocks.ProductDoc(shop, productBlocks, products, p)); err != nil {
			return nil, nil, err
		}
	}
	manifest, err := json.Marshal(m)
	return manifest, docs, err
}

// Preview — документ страницы pageID из несохранённых блоков list на данных, из которых
// собралась бы публикация сейчас (видимые товары, нескрытые отзывы). Та же сборка, что
// в Snapshot, — превью в конструкторе видит ровно то, что получит витрина. Страница
// товара — на товаре nmID, если он на витрине, иначе на первом видимом.
func (s *Service) Preview(ctx context.Context, workspaceID, pageID uuid.UUID, list []blocks.Block, nmID int64) (blocks.Doc, error) {
	d, err := s.Repo.Draft(ctx, workspaceID)
	if err != nil {
		return blocks.Doc{}, err
	}
	i := slices.IndexFunc(d.Pages, func(p repo.Page) bool { return p.ID == pageID })
	if i < 0 {
		return blocks.Doc{}, ErrNotFound
	}
	shop := blocks.Shop{Slug: d.Site.Slug, Title: d.Site.Title}
	products := make([]blocks.Product, 0, len(d.Products))
	for _, p := range d.Products {
		products = append(products, product(p))
	}
	if d.Pages[i].Kind == "catalog" {
		return blocks.CatalogDoc(shop, d.Pages[i].Title, list, products), nil
	}
	if len(products) == 0 {
		return blocks.Doc{}, ErrNoProducts
	}
	current := products[0]
	if j := slices.IndexFunc(products, func(p blocks.Product) bool { return p.NmID == nmID }); j >= 0 {
		current = products[j]
	}
	return blocks.ProductDoc(shop, list, products, current), nil
}

// product — товар из базы в виде для сборки: фото с alt, характеристики одной строкой.
func product(p repo.Product) blocks.Product {
	out := blocks.Product{NmID: p.NmID, Title: p.Title, Brand: p.Brand, VendorCode: p.VendorCode, Subject: p.Subject,
		Description: p.Description, AddedAt: p.AddedAt, Rating: blocks.Rating{Value: p.Rating, Count: p.ReviewCount}}
	for _, r := range p.Reviews {
		out.Reviews = append(out.Reviews, blocks.Review{Rating: r.Rating, Text: r.Text, Pros: r.Pros, Cons: r.Cons,
			Author: r.Author, Answer: r.Answer, Date: r.CreatedAt.UTC().Format(time.DateOnly)})
	}
	for _, src := range p.Photos {
		out.Photos = append(out.Photos, blocks.Image{Src: src, Alt: p.Title})
	}
	for _, c := range catalog.ParseCharacteristics(p.Characteristics) {
		out.Specs = append(out.Specs, blocks.Characteristic{Name: c.Name, Value: strings.Join(c.Values, ", ")})
	}
	return out
}

func pagesByKind(list []repo.Page) map[string]repo.Page {
	m := make(map[string]repo.Page, len(list))
	for _, p := range list {
		m[p.Kind] = p
	}
	return m
}

func decode(raw json.RawMessage) ([]blocks.Block, error) {
	var list []blocks.Block
	if len(raw) == 0 {
		return list, nil
	}
	return list, json.Unmarshal(raw, &list)
}

func theme(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return json.RawMessage(`{}`)
	}
	return raw
}

// Versions — версии витрины пространства, новые первыми.
func (s *Service) Versions(ctx context.Context, workspaceID uuid.UUID) ([]repo.Version, error) {
	return s.Repo.Versions(ctx, workspaceID)
}

// Version — версия с манифестом; чужая или несуществующая — ErrNotFound.
func (s *Service) Version(ctx context.Context, workspaceID uuid.UUID, number int) (repo.Version, error) {
	v, ok, err := s.Repo.Version(ctx, workspaceID, number)
	if err == nil && !ok {
		err = ErrNotFound
	}
	return v, err
}

// Restore — откат на версию number без создания новой; чужая или несуществующая — ErrNotFound.
func (s *Service) Restore(ctx context.Context, workspaceID uuid.UUID, number int) error {
	ok, err := s.Repo.Restore(ctx, workspaceID, number)
	if err == nil && !ok {
		err = ErrNotFound
	}
	return err
}

// Unpublish снимает витрину; не опубликована — ErrNotPublished.
func (s *Service) Unpublish(ctx context.Context, workspaceID uuid.UUID) error {
	ok, err := s.Repo.Unpublish(ctx, workspaceID)
	if err == nil && !ok {
		err = ErrNotPublished
	}
	return err
}

// Public — манифест опубликованной витрины и ETag (id версии); нет или снята — ErrNotFound.
func (s *Service) Public(ctx context.Context, slug string) (string, []byte, error) {
	return etag(s.Repo.Published(ctx, slug))
}

// PublicProduct — документ страницы товара из опубликованной версии.
func (s *Service) PublicProduct(ctx context.Context, slug string, nmID int64) (string, []byte, error) {
	return etag(s.Repo.PublishedProduct(ctx, slug, nmID))
}

func etag(version uuid.UUID, body []byte, ok bool, err error) (string, []byte, error) {
	if err == nil && !ok {
		err = ErrNotFound
	}
	if err != nil {
		return "", nil, err
	}
	return `"` + version.String() + `"`, body, nil
}
