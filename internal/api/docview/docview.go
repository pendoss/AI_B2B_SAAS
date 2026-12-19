// Package docview отдаёт опубликованный документ витрине: тело как сохранено в версии,
// ETag — id версии, If-None-Match с ним — 304 без тела.
package docview

import (
	"errors"
	"net/http"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/publishing"
)

// Write — ответ по результату чтения опубликованного: 200, 304, 404 или 500.
func Write(w http.ResponseWriter, r *http.Request, etag string, body []byte, err error) {
	switch {
	case errors.Is(err, usecase.ErrNotFound):
		problem.Write(w, http.StatusNotFound, "Витрина недоступна", "")
		return
	case err != nil:
		log.L().Error(r.Context(), "read published", "err", err)
		problem.Internal(w)
		return
	}
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "public, max-age=30")
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body)
}
