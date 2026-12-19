// Package httpapi собирает HTTP-роутер из сгенерированного сервера и хендлеров.
// Роуты руками не добавляются: новая операция — в api/schema.yaml.
package httpapi

import (
	"context"
	"net/http"
	"strings"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/bulk_update_products"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/create_session"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/delete_session"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/get_job"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/get_me"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/get_media"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/get_product"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/get_public_media"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/get_public_product"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/get_public_site"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/get_site"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/get_site_version"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/list_product_reviews"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/list_products"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/list_site_versions"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/list_sync_runs"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/moderate_review"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/preview_page"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/publish_site"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/restore_site_version"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/start_sync"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/unpublish_site"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/update_page"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/update_product"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/update_site"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api/upload_media"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/demo"
)

// Sessions — сценарий входа для хендлеров и проверки сессии (реализация — session.Service).
type Sessions interface {
	create_session.Sessions
	get_me.Sessions
	delete_session.Sessions
	auth.Resolver
}

// Catalog — чтение товаров (список и карточка) и импортов (реализация — repository/catalog.Repo).
type Catalog interface {
	list_products.Lister
	get_product.Getter
	list_sync_runs.RunLister
}

// Products — правки продавца к товарам (реализация — usecase/products.Service).
type Products interface {
	update_product.Products
	bulk_update_products.Products
}

// Reviews — отзывы товара и их модерация (реализация — repository/reviews.Repo).
type Reviews interface {
	list_product_reviews.Lister
	moderate_review.Moderator
}

// Publishing — публикация, версии и опубликованное для витрины (реализация — usecase/publishing.Service).
type Publishing interface {
	preview_page.Previewer
	publish_site.Publisher
	list_site_versions.Versions
	get_site_version.Version
	restore_site_version.Restorer
	unpublish_site.Unpublisher
	get_public_site.Sites
	get_public_product.Products
}

// Media — свои картинки продавца (реализация — usecase/media.Service).
type Media interface {
	upload_media.Uploader
	get_media.Media
	get_public_media.Media
}

// Sites — витрина и страницы для конструктора (реализация — usecase/sites.Service).
type Sites interface {
	get_site.Sites
	update_page.Pages
	update_site.Sites
}

type Deps struct {
	Sessions       Sessions
	Catalog        Catalog
	Products       Products
	Reviews        Reviews
	Sites          Sites
	Publishing     Publishing
	Jobs           get_job.Jobs
	Sync           start_sync.Starter
	Media          Media
	StorefrontBase string
	AllowedOrigin  func(origin string) bool
}

func New(d Deps) http.Handler {
	login := create_session.New(d.Sessions, d.StorefrontBase)
	h := api.HandlerFromMux(api.New(api.Handlers{
		BulkUpdateProducts: bulk_update_products.New(d.Products).Handle,
		CreateSession:      login.Handle,
		CreateDemoSession:  login.HandleDemo,
		DeleteSession:      delete_session.New(d.Sessions).Handle,
		GetJob:             get_job.New(d.Jobs).Handle,
		GetMe:              get_me.New(d.Sessions, d.StorefrontBase).Handle,
		GetMedia:           get_media.New(d.Media).Handle,
		GetPublicMedia:     get_public_media.New(d.Media).Handle,
		GetProduct:         get_product.New(d.Catalog).Handle,
		GetPublicProduct:   get_public_product.New(d.Publishing).Handle,
		GetPublicSite:      get_public_site.New(d.Publishing).Handle,
		GetSite:            get_site.New(d.Sites, d.StorefrontBase).Handle,
		GetSiteVersion:     get_site_version.New(d.Publishing).Handle,
		ListProducts:       list_products.New(d.Catalog).Handle,
		ListProductReviews: list_product_reviews.New(d.Reviews).Handle,
		ListSiteVersions:   list_site_versions.New(d.Publishing).Handle,
		ListSyncRuns:       list_sync_runs.New(d.Catalog).Handle,
		ModerateReview:     moderate_review.New(d.Reviews).Handle,
		PreviewPage:        preview_page.New(d.Publishing).Handle,
		PublishSite:        publish_site.New(d.Publishing).Handle,
		RestoreSiteVersion: restore_site_version.New(d.Publishing, d.Sites, d.StorefrontBase).Handle,
		StartSync:          start_sync.New(d.Sync).Handle,
		UnpublishSite:      unpublish_site.New(d.Publishing, d.Sites, d.StorefrontBase).Handle,
		UpdatePage:         update_page.New(d.Sites).Handle,
		UpdateProduct:      update_product.New(d.Products).Handle,
		UpdateSite:         update_site.New(d.Sites, d.StorefrontBase).Handle,
		UploadMedia:        upload_media.New(d.Media).Handle,
	}), http.NewServeMux())
	private := auth.RequireOrigin(d.AllowedOrigin)(auth.Middleware(d.Sessions, func(ctx context.Context, err error) {
		log.L().Error(ctx, "resolve session", "err", err)
	})(demo.ReadOnly(h)))
	// Витрина читает /public/v1 без сессии и Origin: там только GET того, что и так опубликовано.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, PublicPrefix) {
			h.ServeHTTP(w, r)
			return
		}
		private.ServeHTTP(w, r)
	})
}

// PublicPrefix — ручки витрины (wbsite-storefront), открытые без сессии.
const PublicPrefix = "/public/"
