// Package upload_media — POST /v1/media: загрузить логотип или фон баннера.
package upload_media

import (
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/api"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/media"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
	usecase "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/media"
)

// Uploader — загрузка (реализация — usecase/media.Service).
type Uploader interface {
	Upload(ctx context.Context, workspaceID uuid.UUID, kind media.Kind, data []byte) (string, error)
}

type Handler struct{ svc Uploader }

func New(svc Uploader) *Handler { return &Handler{svc: svc} }

// maxForm — самый большой допустимый файл (баннер) и запас на поля формы.
var maxForm = int64(media.MaxBytes[media.Banner] + 64<<10)

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
	ws, ok := auth.WorkspaceID(r.Context())
	if !ok {
		problem.Unauthorized(w)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxForm)
	if err := r.ParseMultipartForm(maxForm); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			problem.Write(w, http.StatusRequestEntityTooLarge, "Файл слишком большой", "Логотип — до 2 МБ, баннер — до 5 МБ.")
			return
		}
		problem.Write(w, http.StatusBadRequest, "Неверный формат запроса", "Нужна форма с полями kind и file")
		return
	}
	defer r.MultipartForm.RemoveAll()
	f, _, err := r.FormFile("file")
	if err != nil {
		problem.Write(w, http.StatusBadRequest, "Неверный формат запроса", "Нужна форма с полями kind и file")
		return
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		problem.Write(w, http.StatusBadRequest, "Не удалось прочитать файл", "")
		return
	}
	file, err := h.svc.Upload(r.Context(), ws, media.Kind(r.FormValue("kind")), data)
	switch {
	case errors.Is(err, usecase.ErrKind):
		problem.Write(w, http.StatusBadRequest, "Неверное назначение картинки", "kind: logo или banner")
	case errors.Is(err, usecase.ErrTooLarge):
		problem.Write(w, http.StatusRequestEntityTooLarge, "Файл слишком большой", "Логотип — до 2 МБ, баннер — до 5 МБ.")
	case errors.Is(err, usecase.ErrFormat):
		problem.Write(w, http.StatusUnsupportedMediaType, "Нужна картинка PNG, JPEG или WebP", "SVG и другие форматы не принимаются.")
	case errors.Is(err, usecase.ErrNotConfigured):
		problem.Write(w, http.StatusServiceUnavailable, "Загрузка картинок пока недоступна", "")
	case err != nil:
		log.L().Error(r.Context(), "upload media", "err", err)
		problem.Internal(w)
	default:
		problem.JSON(w, http.StatusCreated, api.MediaFile{File: file})
	}
}
