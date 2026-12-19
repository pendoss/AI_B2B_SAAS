// Package mediaview отдаёт картинку из хранилища: тип по имени файла, кэш — по вызывающему.
package mediaview

import (
	"errors"
	"io"
	"net/http"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/media"
)

// Write — 200 с телом картинки, 404 или 500. Имя файла — хеш содержимого, поэтому кэш можно держать долго.
func Write(w http.ResponseWriter, r *http.Request, body io.ReadCloser, mime string, err error, cache string) {
	switch {
	case errors.Is(err, usecase.ErrNotFound) || errors.Is(err, usecase.ErrNotConfigured):
		problem.Write(w, http.StatusNotFound, "Картинка не найдена", "")
		return
	case err != nil:
		log.L().Error(r.Context(), "open media", "err", err)
		problem.Internal(w)
		return
	}
	defer body.Close()
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Cache-Control", cache)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = io.Copy(w, body)
}
