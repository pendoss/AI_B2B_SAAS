// Package api — сгенерированный по api/schema.yaml сервер и адаптер к хендлерам.
// server.gen.go руками не правится: go generate ./internal/api/...
package api

//go:generate go tool oapi-codegen -config cfg-api.yaml ../../api/schema.yaml

import (
	"net/http"

	openapi_types "github.com/oapi-codegen/runtime/types"
)

var _ ServerInterface = server{}

type (
	byID      = func(w http.ResponseWriter, r *http.Request, id openapi_types.UUID)
	byVersion = func(w http.ResponseWriter, r *http.Request, number VersionNumber)
)

// Handlers — хендлеры операций; поля именованные, чтобы не перепутать одинаковые типы.
type Handlers struct {
	BulkUpdateProducts http.HandlerFunc
	CreateSession      http.HandlerFunc
	CreateDemoSession  http.HandlerFunc
	DeleteSession      http.HandlerFunc
	GetJob             byID
	GetMe              http.HandlerFunc
	GetMedia           func(w http.ResponseWriter, r *http.Request, file MediaFileName)
	GetProduct         byID
	GetPublicMedia     func(w http.ResponseWriter, r *http.Request, slug Slug, file MediaFileName)
	GetPublicProduct   func(w http.ResponseWriter, r *http.Request, slug Slug, nmID int64)
	GetPublicSite      func(w http.ResponseWriter, r *http.Request, slug Slug)
	GetSite            http.HandlerFunc
	GetSiteVersion     byVersion
	ListProducts       func(w http.ResponseWriter, r *http.Request, params ListProductsParams)
	ListProductReviews func(w http.ResponseWriter, r *http.Request, id openapi_types.UUID, params ListProductReviewsParams)
	ModerateReview     byID
	ListSiteVersions   http.HandlerFunc
	ListSyncRuns       http.HandlerFunc
	StartSync          http.HandlerFunc
	PreviewPage        byID
	PublishSite        http.HandlerFunc
	RestoreSiteVersion byVersion
	UnpublishSite      http.HandlerFunc
	UpdatePage         byID
	UpdateSite         http.HandlerFunc
	UploadMedia        http.HandlerFunc
	UpdateProduct      byID
}

type server struct{ h Handlers }

func New(h Handlers) ServerInterface { return server{h: h} }

func (s server) BulkUpdateProducts(w http.ResponseWriter, r *http.Request) {
	s.h.BulkUpdateProducts(w, r)
}
func (s server) CreateSession(w http.ResponseWriter, r *http.Request) { s.h.CreateSession(w, r) }
func (s server) CreateDemoSession(w http.ResponseWriter, r *http.Request) {
	s.h.CreateDemoSession(w, r)
}
func (s server) DeleteSession(w http.ResponseWriter, r *http.Request) { s.h.DeleteSession(w, r) }
func (s server) GetJob(w http.ResponseWriter, r *http.Request, id openapi_types.UUID) {
	s.h.GetJob(w, r, id)
}
func (s server) GetMe(w http.ResponseWriter, r *http.Request) { s.h.GetMe(w, r) }
func (s server) GetProduct(w http.ResponseWriter, r *http.Request, id openapi_types.UUID) {
	s.h.GetProduct(w, r, id)
}
func (s server) GetPublicProduct(w http.ResponseWriter, r *http.Request, slug Slug, nmID int64) {
	s.h.GetPublicProduct(w, r, slug, nmID)
}
func (s server) GetPublicSite(w http.ResponseWriter, r *http.Request, slug Slug) {
	s.h.GetPublicSite(w, r, slug)
}
func (s server) GetSite(w http.ResponseWriter, r *http.Request) { s.h.GetSite(w, r) }
func (s server) GetSiteVersion(w http.ResponseWriter, r *http.Request, number VersionNumber) {
	s.h.GetSiteVersion(w, r, number)
}
func (s server) ListProducts(w http.ResponseWriter, r *http.Request, params ListProductsParams) {
	s.h.ListProducts(w, r, params)
}
func (s server) ListProductReviews(w http.ResponseWriter, r *http.Request, id openapi_types.UUID, params ListProductReviewsParams) {
	s.h.ListProductReviews(w, r, id, params)
}
func (s server) ModerateReview(w http.ResponseWriter, r *http.Request, id openapi_types.UUID) {
	s.h.ModerateReview(w, r, id)
}
func (s server) ListSiteVersions(w http.ResponseWriter, r *http.Request) { s.h.ListSiteVersions(w, r) }
func (s server) ListSyncRuns(w http.ResponseWriter, r *http.Request)     { s.h.ListSyncRuns(w, r) }
func (s server) StartSync(w http.ResponseWriter, r *http.Request)        { s.h.StartSync(w, r) }
func (s server) PreviewPage(w http.ResponseWriter, r *http.Request, id openapi_types.UUID) {
	s.h.PreviewPage(w, r, id)
}
func (s server) PublishSite(w http.ResponseWriter, r *http.Request) { s.h.PublishSite(w, r) }
func (s server) RestoreSiteVersion(w http.ResponseWriter, r *http.Request, number VersionNumber) {
	s.h.RestoreSiteVersion(w, r, number)
}
func (s server) UnpublishSite(w http.ResponseWriter, r *http.Request) { s.h.UnpublishSite(w, r) }
func (s server) UpdatePage(w http.ResponseWriter, r *http.Request, id openapi_types.UUID) {
	s.h.UpdatePage(w, r, id)
}
func (s server) UpdateSite(w http.ResponseWriter, r *http.Request) { s.h.UpdateSite(w, r) }
func (s server) UpdateProduct(w http.ResponseWriter, r *http.Request, id openapi_types.UUID) {
	s.h.UpdateProduct(w, r, id)
}
func (s server) GetMedia(w http.ResponseWriter, r *http.Request, file MediaFileName) {
	s.h.GetMedia(w, r, file)
}
func (s server) GetPublicMedia(w http.ResponseWriter, r *http.Request, slug Slug, file MediaFileName) {
	s.h.GetPublicMedia(w, r, slug, file)
}
func (s server) UploadMedia(w http.ResponseWriter, r *http.Request) { s.h.UploadMedia(w, r) }
