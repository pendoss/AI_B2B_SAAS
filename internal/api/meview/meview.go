// Package meview переводит session.Me и конец сессии в ответ API (общий для входа и GET /v1/me).
package meview

import (
	"time"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/siteview"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/session"
)

func From(m session.Me, storefrontBase string, sessionExpires time.Time) api.Me {
	scopes := make([]api.TokenStatusScopes, 0, len(m.Token.Scopes))
	for _, s := range m.Token.Scopes {
		scopes = append(scopes, api.TokenStatusScopes(s))
	}
	tok := api.TokenStatus{
		Last4: m.Token.Last4, Scopes: scopes, ReadOnly: m.Token.ReadOnly, Sandbox: m.Token.Sandbox,
		Status: api.TokenStatusStatus(m.TokenStatus),
	}
	if !m.Token.ExpiresAt.IsZero() {
		t := m.Token.ExpiresAt
		tok.ExpiresAt = &t
	}
	site := api.SiteSummary{Slug: m.SiteSlug, Status: api.SiteSummaryStatus(m.SiteStatus), Url: siteview.URL(storefrontBase, m.SiteSlug, m.SiteStatus)}
	return api.Me{WorkspaceId: m.WorkspaceID, ShopName: m.ShopName, Token: tok, Site: site, Demo: &m.Demo, SessionExpiresAt: sessionExpires}
}
