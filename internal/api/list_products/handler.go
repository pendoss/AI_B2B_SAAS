// Package list_products — GET /v1/products: товары пространства продавца.
package list_products

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
)

// Lister — список товаров (реализация — repository/catalog.Repo).
type Lister interface {
	List(ctx context.Context, q catalog.ListQuery) ([]catalog.ListItem, int, error)
}

type Handler struct{ repo Lister }

func New(repo Lister) *Handler { return &Handler{repo: repo} }

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request, p api.ListProductsParams) {
	ws, ok := auth.WorkspaceID(r.Context())
	if !ok {
		problem.Unauthorized(w)
		return
	}
	q := catalog.ListQuery{WorkspaceID: ws, Limit: 50}
	if p.Limit != nil && *p.Limit >= 1 && *p.Limit <= 200 {
		q.Limit = *p.Limit
	}
	if p.Q != nil {
		q.Search = strings.TrimSpace(*p.Q)
	}
	if p.Cursor != nil && *p.Cursor != "" {
		nm, err := strconv.ParseInt(*p.Cursor, 10, 64)
		if err != nil {
			problem.Write(w, http.StatusBadRequest, "Неверный курсор страницы", "")
			return
		}
		q.After = &catalog.ListCursor{NmID: nm}
	}
	items, total, err := h.repo.List(r.Context(), q)
	if err != nil {
		log.L().Error(r.Context(), "list products", "err", err)
		problem.Internal(w)
		return
	}
	out := api.ProductList{Items: make([]api.ProductListItem, 0, len(items)), Total: total}
	for _, it := range items {
		out.Items = append(out.Items, api.ProductListItem{
			Id: it.ID, NmId: it.NmID, Title: it.Title, Brand: opt(it.Brand), VendorCode: opt(it.VendorCode),
			Subject: opt(it.Subject), Photo: opt(it.Photo), PhotosCount: it.PhotosCount, Visible: it.Visible,
			Status: api.ProductListItemStatus(it.Status),
		})
	}
	if len(items) == q.Limit {
		c := strconv.FormatInt(items[len(items)-1].NmID, 10)
		out.NextCursor = &c
	}
	problem.JSON(w, http.StatusOK, out)
}

func opt(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
