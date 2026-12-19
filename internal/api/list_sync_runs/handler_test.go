package list_sync_runs

// Хендлер зависит от интерфейса RunLister, поэтому проверяется без базы.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
)

type stubRuns struct {
	gotWS    uuid.UUID
	gotLimit int
	runs     []catalog.SyncRun
	err      error
}

func (s *stubRuns) RecentRuns(_ context.Context, ws uuid.UUID, limit int) ([]catalog.SyncRun, error) {
	s.gotWS, s.gotLimit = ws, limit
	return s.runs, s.err
}

func TestListSyncRuns(t *testing.T) {
	ws := uuid.Must(uuid.NewV7())
	call := func(s *stubRuns, signedIn bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/v1/sync/runs", nil)
		if signedIn {
			r = r.WithContext(auth.WithWorkspace(r.Context(), ws))
		}
		w := httptest.NewRecorder()
		New(s).Handle(w, r)
		return w
	}

	anon := &stubRuns{}
	if w := call(anon, false); w.Code != http.StatusUnauthorized || anon.gotLimit != 0 {
		t.Fatalf("anonymous = %d, репозиторий вызван: %v", w.Code, anon.gotLimit != 0)
	}
	if w := call(&stubRuns{err: errors.New("db down")}, true); w.Code != http.StatusInternalServerError {
		t.Fatalf("db error = %d", w.Code)
	}

	// Импортов еще не было: пустой список, а не null.
	w := call(&stubRuns{}, true)
	if w.Code != http.StatusOK || w.Body.String() != "{\"items\":[]}\n" {
		t.Fatalf("empty = %d %q", w.Code, w.Body.String())
	}

	started := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	finished := started.Add(time.Minute)
	s := &stubRuns{runs: []catalog.SyncRun{
		{ID: uuid.Must(uuid.NewV7()), Kind: "cards", Status: "running", StartedAt: started, Added: 3},
		{ID: uuid.Must(uuid.NewV7()), Kind: "cards", Status: "done", StartedAt: started, FinishedAt: &finished,
			Added: 30, Updated: 4, Archived: 2, Failed: 1},
	}}
	w = call(s, true)
	var out struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || w.Code != http.StatusOK {
		t.Fatalf("code = %d, err = %v", w.Code, err)
	}
	if s.gotWS != ws || s.gotLimit != 10 {
		t.Fatalf("repo called with %v, %d", s.gotWS, s.gotLimit)
	}
	if len(out.Items) != 2 || out.Items[0]["status"] != "running" || out.Items[0]["finishedAt"] != nil {
		t.Fatalf("running = %v", out.Items)
	}
	done := out.Items[1]
	if done["status"] != "done" || done["kind"] != "cards" || done["added"] != 30.0 || done["updated"] != 4.0 ||
		done["archived"] != 2.0 || done["failed"] != 1.0 || done["finishedAt"] != "2026-12-01T10:01:00Z" {
		t.Fatalf("done = %v", done)
	}
}
