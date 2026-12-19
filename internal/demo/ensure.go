package demo

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/accounts"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/reviews"
)

// Порты — те же репозитории, что пишут импорт и кабинет: демо собирается обычным путём.
type (
	Tx interface {
		Do(ctx context.Context, fn func(context.Context) error) error
	}
	Accounts interface {
		FindConnection(ctx context.Context, sandbox bool, sellerID string) (accounts.Connection, bool, error)
		CreateWorkspace(ctx context.Context, w accounts.NewWorkspace) error
		Overview(ctx context.Context, workspaceID uuid.UUID) (accounts.Overview, error)
	}
	Catalog interface {
		UpsertProduct(ctx context.Context, p catalog.Product, newAssetID func() uuid.UUID) (uuid.UUID, catalog.UpsertResult, error)
		UpsertReview(ctx context.Context, rv catalog.Review) (catalog.UpsertResult, error)
		StartRun(ctx context.Context, id, connectionID uuid.UUID, kind string) error
		SaveProgress(ctx context.Context, run catalog.SyncRun) error
		FinishRun(ctx context.Context, id uuid.UUID, status string, errMsg string) error
	}
	Overrides interface {
		SetVisible(ctx context.Context, workspaceID, productID uuid.UUID, visible bool) (status string, written, found bool, err error)
	}
	Moderator interface {
		Moderate(ctx context.Context, workspaceID, reviewID uuid.UUID, status string, pinned bool) (reviews.Review, bool, error)
	}
	Publisher interface {
		Publish(ctx context.Context, workspaceID, siteID uuid.UUID) (int, error)
	}
)

type Seeder struct {
	Tx        Tx
	Accounts  Accounts
	Catalog   Catalog
	Overrides Overrides
	Reviews   Moderator
	Publisher Publisher
}

// Ensure создаёт демо-магазин, если его нет, обновляет товары и отзывы до текущего
// наполнения и публикует витрину, если она ещё черновик или наполнение изменилось.
func (s *Seeder) Ensure(ctx context.Context) error {
	var changed bool
	err := s.Tx.Do(ctx, func(ctx context.Context) (err error) {
		changed, err = s.seed(ctx)
		return err
	})
	if err != nil {
		return fmt.Errorf("demo: seed: %w", err)
	}
	o, err := s.Accounts.Overview(ctx, WorkspaceID)
	if err != nil {
		return fmt.Errorf("demo: overview: %w", err)
	}
	if changed || o.SiteStatus != "published" {
		if _, err := s.Publisher.Publish(ctx, WorkspaceID, SiteID); err != nil {
			return fmt.Errorf("demo: publish: %w", err)
		}
	}
	return nil
}

func (s *Seeder) seed(ctx context.Context) (changed bool, err error) {
	_, found, err := s.Accounts.FindConnection(ctx, true, SellerID)
	if err != nil {
		return false, err
	}
	if !found {
		if err := s.Accounts.CreateWorkspace(ctx, workspace()); err != nil {
			return false, err
		}
		if err := s.importReport(ctx); err != nil {
			return false, err
		}
		changed = true
	}
	for _, it := range items {
		p := product(it)
		_, res, err := s.Catalog.UpsertProduct(ctx, p, func() uuid.UUID { return uuid.Must(uuid.NewV7()) })
		if err != nil {
			return false, err
		}
		changed = changed || res != catalog.Unchanged
		if _, _, _, err := s.Overrides.SetVisible(ctx, WorkspaceID, p.ID, true); err != nil {
			return false, err
		}
		for i, r := range it.reviews {
			rv := catalog.Review{ID: id("review", it.nm*100+int64(i)), ConnectionID: ConnectionID, ExternalID: fmt.Sprintf("demo-%d-%d", it.nm, i),
				NmID: it.nm, Rating: r.rating, Text: r.text, Pros: r.pros, Cons: r.cons, Author: r.author, Answer: r.answer, CreatedAt: mustDate(r.date)}
			res, err := s.Catalog.UpsertReview(ctx, rv)
			if err != nil {
				return false, err
			}
			changed = changed || res != catalog.Unchanged
			if r.status != "" && res == catalog.Added { // решение продавца — только для нового отзыва
				if _, _, err := s.Reviews.Moderate(ctx, WorkspaceID, rv.ID, r.status, r.pinned); err != nil {
					return false, err
				}
			}
		}
	}
	return changed, nil
}

// importReport — отчёт «импорт завершён» в разделе «Товары», как после настоящего входа.
func (s *Seeder) importReport(ctx context.Context) error {
	run := id("run", 1)
	if err := s.Catalog.StartRun(ctx, run, ConnectionID, "cards"); err != nil {
		return err
	}
	if err := s.Catalog.SaveProgress(ctx, catalog.SyncRun{ID: run, Added: len(items), Cursor: json.RawMessage(`{}`)}); err != nil {
		return err
	}
	return s.Catalog.FinishRun(ctx, run, "done", "")
}

func workspace() accounts.NewWorkspace {
	return accounts.NewWorkspace{
		WorkspaceID: WorkspaceID, ConnectionID: ConnectionID, SiteID: SiteID,
		Name: shopName, Sandbox: true, SellerID: SellerID, Slug: Slug,
		Pages: []accounts.NewPage{
			{ID: id("page", 1), Kind: "catalog", Path: "/", Title: shopName, Blocks: mustJSON(catalogBlocks)},
			{ID: id("page", 2), Kind: "product", Path: "/p/:product", Title: "Товар", Blocks: mustJSON(productBlocks)},
		},
	}
}

func product(it item) catalog.Product {
	chars := make([]map[string]any, 0, len(it.specs))
	for _, c := range it.specs {
		chars = append(chars, map[string]any{"name": c[0], "value": []string{c[1]}})
	}
	photos := make([]string, 0, len(it.photos))
	for i, ph := range it.photos {
		photos = append(photos, photoURL(ph, i+1))
	}
	p := catalog.Product{
		ID: id("product", it.nm), WorkspaceID: WorkspaceID, ConnectionID: ConnectionID, ExternalID: it.nm,
		VendorCode: it.vendorCode, Title: it.title, Brand: shopName, Subject: it.subject, Description: it.description,
		Characteristics: mustJSON(chars), PhotoURLs: photos,
	}
	h := sha256.Sum256(mustJSON([]any{p.VendorCode, p.Title, p.Subject, p.Description, chars, photos}))
	p.SourceHash = h[:]
	return p
}

func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}
