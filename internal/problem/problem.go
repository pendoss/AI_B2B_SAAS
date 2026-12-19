// Package problem пишет ошибки API в формате RFC 9457 (application/problem+json).
// Текст для человека не раскрывает устройство сервиса; причина — в лог.
package problem

import (
	"encoding/json"
	"net/http"
)

type Problem struct {
	Type   string       `json:"type,omitempty"`
	Title  string       `json:"title"`
	Status int          `json:"status"`
	Detail string       `json:"detail,omitempty"`
	Errors []FieldError `json:"errors,omitempty"`
}

// FieldError — ошибка проверки в блоке или поле (расширение RFC 9457).
type FieldError struct {
	Page    string `json:"page,omitempty"`
	BlockID string `json:"blockId,omitempty"`
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
}

func Write(w http.ResponseWriter, status int, title, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Problem{Title: title, Status: status, Detail: detail})
}

// Invalid — 422 со списком ошибок по полям: продавец видит их у блоков.
func Invalid(w http.ResponseWriter, title string, errs []FieldError) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(http.StatusUnprocessableEntity)
	_ = json.NewEncoder(w).Encode(Problem{Title: title, Status: http.StatusUnprocessableEntity, Errors: errs})
}

// JSON пишет успешный ответ.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Unauthorized — общий ответ для запросов без сессии.
func Unauthorized(w http.ResponseWriter) {
	Write(w, http.StatusUnauthorized, "Войдите по токену WB", "")
}

// Internal — непредвиденная ошибка; причина уже в логе.
func Internal(w http.ResponseWriter) {
	Write(w, http.StatusInternalServerError, "Что-то пошло не так. Попробуйте ещё раз через минуту", "")
}
