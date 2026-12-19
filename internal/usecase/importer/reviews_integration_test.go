//go:build integration

package importer_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/gateway/wb"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/jobs"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/reviews"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/tasks"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/importer"
)

// limitedReviews — WB с лимитом «один запрос»: каждый второй вызов просит подождать.
type limitedReviews struct {
	calls int
	asked []wb.FeedbackList
}

func (l *limitedReviews) ListFeedbacks(_ context.Context, list wb.FeedbackList, _ int) (wb.FeedbacksPage, error) {
	if l.calls++; l.calls%2 == 0 {
		return wb.FeedbacksPage{}, &wb.RateLimitError{After: 705 * time.Second}
	}
	l.asked = append(l.asked, list)
	f := wb.Feedback{ID: string(rune('a' + int(list))), Text: "ok", ProductValuation: 5, CreatedDate: time.Now()}
	f.ProductDetails.NmID = 101
	return wb.FeedbacksPage{Feedbacks: []wb.Feedback{f}, Done: true}, nil
}

// Лимит WB посреди импорта: полученное сохранено, прогон ждёт своей задачи в очереди и
// продолжается со следующего списка. Отзывы к одному варианту видны у всей склейки.
func TestImportReviewsContinuesAfterRateLimit(t *testing.T) {
	ctx := context.Background()
	s := openShop(t)
	other := card(201, "Из другой склейки")
	other.ImtID = 2
	if err := s.importer(pages{{card(101, "Куртка"), card(102, "Куртка синяя"), other}}).ImportCards(ctx, uuid.Must(uuid.NewV7()), s.workspaceID, s.connectionID); err != nil {
		t.Fatal(err)
	}
	task := tasks.ImportReviews{ConnectionID: s.connectionID}
	run, _, err := jobs.New(s.pdb).EnqueueID(ctx, task.Kind(), s.workspaceID, task, task.UniqueKey())
	if err != nil {
		t.Fatal(err)
	}
	src := &limitedReviews{}
	im := s.importer(nil)
	im.NewReviewsWB = func(string, bool) importer.ReviewLister { return src }

	for i := range 2 {
		err := im.ImportReviews(ctx, run, s.workspaceID, s.connectionID)
		var limit *wb.RateLimitError
		if !errors.As(err, &limit) || errors.Is(err, importer.ErrPermanent) {
			t.Fatalf("заход %d: %v", i, err)
		}
		r, _, _ := s.cat.GetRun(ctx, run)
		if r.Status != "running" || r.Added != i+1 {
			t.Fatalf("заход %d: %+v", i, r)
		}
	}
	if recent, err := s.cat.RecentRuns(ctx, s.workspaceID, 1); err != nil || recent[0].ID != run || recent[0].NextAt == nil {
		t.Fatalf("ожидание не видно: %+v %v", recent, err)
	}
	if err := im.ImportReviews(ctx, run, s.workspaceID, s.connectionID); err != nil {
		t.Fatal(err)
	}
	if r, _, _ := s.cat.GetRun(ctx, run); r.Status != "done" || r.Added != 3 || len(src.asked) != 3 || src.asked[2] != wb.FeedbacksArchive {
		t.Fatalf("прогон = %+v, списки %v", r, src.asked)
	}

	for nm, want := range map[int64]int{101: 3, 102: 3, 201: 0} {
		var id uuid.UUID
		if err := s.pdb.Pool.QueryRow(ctx, `SELECT id FROM products WHERE external_id = $1`, nm).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if p, found, err := reviews.New(s.pdb).List(ctx, s.workspaceID, id, 0, 20); err != nil || !found || p.Total != want || p.Shown != want {
			t.Fatalf("%d: %+v %v %v, нужно %d", nm, p, found, err, want)
		}
	}
}
