// Package reviewview переводит отзыв из репозитория в ответ API.
package reviewview

import (
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/reviews"
)

// Review — отзыв в ответе GET /v1/products/{id}/reviews и PATCH /v1/reviews/{id}.
func Review(rv reviews.Review) api.Review {
	return api.Review{
		Id: rv.ID, Rating: rv.Rating, Text: opt(rv.Text), Pros: opt(rv.Pros), Cons: opt(rv.Cons),
		Author: opt(rv.Author), Answer: opt(rv.Answer), CreatedAt: rv.CreatedAt,
		Status: api.ReviewStatus(rv.Status), Pinned: rv.Pinned,
	}
}

func opt(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
