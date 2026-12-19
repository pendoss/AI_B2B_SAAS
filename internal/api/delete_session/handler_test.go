package delete_session

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
)

// spySessions записывает, с каким токеном вызвали выход.
type spySessions struct {
	tokens []string
	err    error
}

func (s *spySessions) Logout(_ context.Context, token string) error {
	s.tokens = append(s.tokens, token)
	return s.err
}

func TestDeleteSession(t *testing.T) {
	call := func(s *spySessions, cookie string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodDelete, "/v1/session", nil)
		if cookie != "" {
			r.AddCookie(&http.Cookie{Name: auth.CookieName, Value: cookie})
		}
		w := httptest.NewRecorder()
		New(s).Handle(w, r)
		return w
	}
	cleared := func(w *httptest.ResponseRecorder) bool {
		cs := w.Result().Cookies()
		return len(cs) == 1 && cs[0].Name == auth.CookieName && cs[0].Value == "" && cs[0].MaxAge < 0
	}

	s := &spySessions{}
	if w := call(s, "tok"); w.Code != http.StatusNoContent || !cleared(w) || len(s.tokens) != 1 || s.tokens[0] != "tok" {
		t.Fatalf("logout = %d, tokens = %v", w.Code, s.tokens)
	}
	// Без cookie выход тоже успешен, в базу не ходим.
	s = &spySessions{}
	if w := call(s, ""); w.Code != http.StatusNoContent || !cleared(w) || len(s.tokens) != 0 {
		t.Fatalf("no cookie = %d, tokens = %v", w.Code, s.tokens)
	}
	// Сбой базы не мешает выйти: cookie все равно стирается.
	s = &spySessions{err: errors.New("db down")}
	if w := call(s, "tok"); w.Code != http.StatusNoContent || !cleared(w) {
		t.Fatalf("db error = %d", w.Code)
	}
}
