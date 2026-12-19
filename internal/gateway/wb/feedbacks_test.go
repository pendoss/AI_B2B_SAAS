package wb

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListFeedbacks(t *testing.T) {
	var urls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urls = append(urls, r.URL.RequestURI())
		if r.URL.Path == "/api/v1/feedbacks/archive" {
			_, _ = w.Write([]byte(`{"data":null,"error":true,"errorText":"сломалось"}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":{"countUnanswered":1,"feedbacks":[
			{"id":"f1","text":"Тёплая","pros":"","cons":"Долго ехала","productValuation":5,
			 "createdDate":"2024-09-26T10:20:48+03:00","answer":null,"productDetails":{"nmId":11},
			 "userName":"Анна","matchingSize":"ok"},
			{"id":"f2","text":"","productValuation":3,"createdDate":"2024-09-27T10:00:00Z",
			 "answer":{"text":"Спасибо!"},"productDetails":{"nmId":12}}]},
			"error":false,"errorText":""}`))
	}))
	defer srv.Close()
	c := NewClient(srv.Client(), "tok", false, WithHosts(Hosts{APIFeedbacks: srv.URL}), withSleep(noSleep))

	p, err := c.ListFeedbacks(context.Background(), FeedbacksAnswered, 5000)
	if err != nil {
		t.Fatal(err)
	}
	if !p.Done || len(p.Feedbacks) != 2 {
		t.Fatalf("page = %+v", p)
	}
	f1, f2 := p.Feedbacks[0], p.Feedbacks[1]
	if f1.ID != "f1" || f1.ProductValuation != 5 || f1.ProductDetails.NmID != 11 || f1.UserName != "Анна" ||
		f1.Cons != "Долго ехала" || f1.AnswerText() != "" || f1.CreatedDate.UTC().Hour() != 7 {
		t.Fatalf("f1 = %+v", f1)
	}
	if f2.AnswerText() != "Спасибо!" {
		t.Fatalf("f2 answer = %q", f2.AnswerText())
	}
	if _, err := c.ListFeedbacks(context.Background(), FeedbacksArchive, 0); err == nil || err.Error() != "wb: feedbacks: сломалось" {
		t.Fatalf("archive err = %v", err)
	}
	if _, err := c.ListFeedbacks(context.Background(), FeedbacksUnanswered, 0); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"/api/v1/feedbacks?isAnswered=true&take=5000&skip=5000&order=dateAsc",
		"/api/v1/feedbacks/archive?take=5000&skip=0&order=dateAsc",
		"/api/v1/feedbacks?isAnswered=false&take=5000&skip=0&order=dateAsc",
	}
	for i, u := range want {
		if urls[i] != u {
			t.Errorf("request %d = %s, want %s", i, urls[i], u)
		}
	}
}
