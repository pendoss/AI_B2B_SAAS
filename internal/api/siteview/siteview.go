// Package siteview переводит витрину и страницы из репозитория в ответ API.
package siteview

import (
	"encoding/json"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/publishing"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/sites"
)

func Page(p sites.Page) (api.Page, error) {
	blocks := []api.Block{}
	if len(p.Blocks) > 0 {
		if err := json.Unmarshal(p.Blocks, &blocks); err != nil {
			return api.Page{}, err
		}
	}
	for i := range blocks {
		if blocks[i].Props == nil {
			blocks[i].Props = map[string]interface{}{}
		}
	}
	return api.Page{Id: p.ID, Kind: api.PageKind(p.Kind), Path: p.Path, Title: p.Title, Blocks: blocks, UpdatedAt: p.UpdatedAt}, nil
}

func Site(s sites.Site, storefrontBase string) (api.Site, error) {
	out := api.Site{Id: s.ID, Slug: s.Slug, Title: s.Title, Status: api.SiteStatus(s.Status), Pages: make([]api.Page, 0, len(s.Pages)),
		Url: URL(storefrontBase, s.Slug, s.Status)}
	if len(s.Theme) > 0 {
		var theme api.SiteTheme
		if err := json.Unmarshal(s.Theme, &theme); err != nil {
			return api.Site{}, err
		}
		out.Theme = &theme
	}
	for _, p := range s.Pages {
		ap, err := Page(p)
		if err != nil {
			return api.Site{}, err
		}
		out.Pages = append(out.Pages, ap)
	}
	return out, nil
}

// URL — адрес витрины, если она опубликована (иначе nil).
func URL(storefrontBase, slug, status string) *string {
	if status != "published" {
		return nil
	}
	u := storefrontBase + "/s/" + slug
	return &u
}

// Summary — витрина коротко: адрес, статус, ссылка.
func Summary(s sites.Site, storefrontBase string) api.SiteSummary {
	return api.SiteSummary{Slug: s.Slug, Status: api.SiteSummaryStatus(s.Status), Url: URL(storefrontBase, s.Slug, s.Status)}
}

// Version — версия витрины без манифеста.
func Version(v publishing.Version) api.SiteVersion {
	return api.SiteVersion{Number: v.Number, CreatedAt: v.CreatedAt, ProductsCount: v.ProductsCount, Current: v.Current}
}
