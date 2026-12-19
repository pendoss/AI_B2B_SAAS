// Package productview переводит товар из репозитория в ответ API.
package productview

import (
	"encoding/json"
	"fmt"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
)

// Product — товар из репозитория в ответе API: Product у GET и PATCH /v1/products/{id}.
func Product(d catalog.Detail) api.Product {
	out := api.Product{
		Id: d.ID, NmId: d.NmID, Title: d.Title, Description: d.Description,
		VendorCode: opt(d.VendorCode), Brand: opt(d.Brand), Subject: opt(d.Subject),
		Status: api.ProductStatus(d.Status), Visible: d.Visible, ReviewsVisible: d.ReviewsVisible,
		Photos:          make([]api.ProductPhoto, 0, len(d.Photos)),
		Characteristics: characteristics(d.Characteristics),
		WbUrl:           fmt.Sprintf("https://www.wildberries.ru/catalog/%d/detail.aspx", d.NmID),
		SourceUpdatedAt: d.SourceUpdatedAt, UpdatedAt: d.UpdatedAt,
	}
	if d.GroupID != 0 {
		out.GroupId = &d.GroupID
	}
	for _, ph := range d.Photos {
		out.Photos = append(out.Photos, api.ProductPhoto{Id: ph.AssetID, Url: ph.URL, Visible: ph.Visible})
	}
	return out
}

func opt(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func characteristics(raw json.RawMessage) []api.ProductCharacteristic {
	out := []api.ProductCharacteristic{}
	for _, c := range catalog.ParseCharacteristics(raw) {
		out = append(out, api.ProductCharacteristic{Name: c.Name, Values: c.Values})
	}
	return out
}
