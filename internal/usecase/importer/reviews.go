package importer

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/gateway/wb"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
)

// ReviewLister — отзывы WB (реализация — *wb.Client).
type ReviewLister interface {
	ListFeedbacks(ctx context.Context, list wb.FeedbackList, skip int) (wb.FeedbacksPage, error)
}

// reviewsCursor — где остановился прогон: номер списка в wb.FeedbackLists и сколько в нём пройдено.
type reviewsCursor struct {
	List int `json:"list"`
	Skip int `json:"skip"`
}

// ImportReviews проходит отзывы подключения во всех списках WB и пишет их к уже
// импортированным товарам. Модерацию не трогает: новый отзыв виден на витрине после
// публикации, скрытый продавцом остаётся скрытым. runID = id задачи: повтор продолжает с курсора.
func (im *Importer) ImportReviews(ctx context.Context, runID, workspaceID, connectionID uuid.UUID) error {
	var cur reviewsCursor
	run, _, err := im.resumeRun(ctx, runID, connectionID, "reviews", &cur)
	if err != nil {
		return err
	}
	client, err := openClient(ctx, im.Tokens, workspaceID, im.NewReviewsWB)
	if err != nil {
		return im.giveUp(ctx, runID, reasonToken, err)
	}
	for cur.List < len(wb.FeedbackLists) {
		page, err := client.ListFeedbacks(ctx, wb.FeedbackLists[cur.List], cur.Skip)
		if err != nil {
			return im.listFailed(ctx, runID, err)
		}
		cur.Skip += len(page.Feedbacks)
		// Дальше skip WB не пускает: остаток списка не получить, идём к следующему.
		if page.Done || cur.Skip > wb.FeedbacksMaxSkip {
			cur.List, cur.Skip = cur.List+1, 0
		}
		if err := im.saveReviews(ctx, &run, connectionID, page.Feedbacks, cur); err != nil {
			return err
		}
	}
	return im.Catalog.FinishRun(ctx, runID, "done", "")
}

// saveReviews в одной транзакции пишет отзывы страницы, счётчики и курсор.
func (im *Importer) saveReviews(ctx context.Context, run *catalog.SyncRun, connectionID uuid.UUID, list []wb.Feedback, cur reviewsCursor) error {
	return im.DB.Do(ctx, func(ctx context.Context) error {
		for _, f := range list {
			rv, err := toReview(f, connectionID)
			if err != nil {
				run.Failed++
				log.L().Warn(ctx, "import review", "review_id", f.ID, "err", err)
				continue
			}
			res, err := im.Catalog.UpsertReview(ctx, rv)
			if err != nil {
				return err
			}
			switch res {
			case catalog.Added:
				run.Added++
			case catalog.Updated:
				run.Updated++
			}
		}
		run.Cursor, _ = json.Marshal(cur)
		return im.Catalog.SaveProgress(ctx, *run)
	})
}

func toReview(f wb.Feedback, connectionID uuid.UUID) (catalog.Review, error) {
	switch {
	case f.ID == "" || f.ProductDetails.NmID == 0:
		return catalog.Review{}, errors.New("review without id or nmId")
	case f.ProductValuation < 1 || f.ProductValuation > 5:
		return catalog.Review{}, errors.New("rating out of 1..5")
	case f.CreatedDate.IsZero():
		return catalog.Review{}, errors.New("review without date")
	}
	return catalog.Review{
		ID: mustV7(), ConnectionID: connectionID, ExternalID: f.ID, NmID: f.ProductDetails.NmID,
		Rating: f.ProductValuation, Text: f.Text, Pros: f.Pros, Cons: f.Cons, Author: f.UserName,
		Answer: f.AnswerText(), MatchingSize: f.MatchingSize, CreatedAt: f.CreatedDate,
	}, nil
}
