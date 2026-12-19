package wb

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// FeedbackList — откуда берутся отзывы: WB делит их на необработанные, обработанные и архив
// (с ответом, без ответа дольше 30 дней или без текста и фото). Полный проход — все три.
type FeedbackList int

const (
	FeedbacksUnanswered FeedbackList = iota
	FeedbacksAnswered
	FeedbacksArchive
)

// FeedbackLists — списки в порядке полного прохода.
var FeedbackLists = []FeedbackList{FeedbacksUnanswered, FeedbacksAnswered, FeedbacksArchive}

const (
	// FeedbacksPageLimit — take: больше WB не отдаёт за запрос.
	FeedbacksPageLimit = 5000
	// FeedbacksMaxSkip — skip у /api/v1/feedbacks не больше 199 990.
	FeedbacksMaxSkip = 199990
)

type Feedback struct {
	ID               string    `json:"id"`
	Text             string    `json:"text"`
	Pros             string    `json:"pros"`
	Cons             string    `json:"cons"`
	ProductValuation int       `json:"productValuation"`
	CreatedDate      time.Time `json:"createdDate"`
	Answer           *struct {
		Text string `json:"text"`
	} `json:"answer"` // null — ответа нет
	ProductDetails struct {
		NmID int64 `json:"nmId"`
	} `json:"productDetails"`
	UserName     string `json:"userName"`
	MatchingSize string `json:"matchingSize"`
}

// AnswerText — текст ответа продавца или "".
func (f Feedback) AnswerText() string {
	if f.Answer == nil {
		return ""
	}
	return f.Answer.Text
}

// FeedbacksPage — страница отзывов. Done — в этом списке страниц больше нет.
type FeedbacksPage struct {
	Feedbacks []Feedback
	Done      bool
}

// ListFeedbacks возвращает страницу отзывов списка list после skip, старые первыми:
// новые отзывы дописываются в конец и не сдвигают уже пройденные страницы.
func (c *Client) ListFeedbacks(ctx context.Context, list FeedbackList, skip int) (FeedbacksPage, error) {
	path := "/api/v1/feedbacks/archive?"
	switch list {
	case FeedbacksUnanswered:
		path = "/api/v1/feedbacks?isAnswered=false&"
	case FeedbacksAnswered:
		path = "/api/v1/feedbacks?isAnswered=true&"
	}
	path += fmt.Sprintf("take=%d&skip=%d&order=dateAsc", FeedbacksPageLimit, skip)
	var r struct {
		Data struct {
			Feedbacks []Feedback `json:"feedbacks"`
		} `json:"data"`
		Error     bool   `json:"error"`
		ErrorText string `json:"errorText"`
	}
	if err := c.do(ctx, APIFeedbacks, http.MethodGet, path, nil, &r); err != nil {
		return FeedbacksPage{}, err
	}
	if r.Error {
		return FeedbacksPage{}, errors.New("wb: feedbacks: " + r.ErrorText)
	}
	return FeedbacksPage{Feedbacks: r.Data.Feedbacks, Done: len(r.Data.Feedbacks) < FeedbacksPageLimit}, nil
}
