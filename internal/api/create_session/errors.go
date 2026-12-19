package create_session

import (
	"errors"
	"net/http"
	"strings"

	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/problem"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/session"
)

// link — звено цепочки обязанностей: распознаёт ошибку и пишет ответ (true)
// либо передаёт её следующему звену (false).
type link func(w http.ResponseWriter, r *http.Request, err error) bool

// loginErrors — цепочка для ошибок входа. Порядок важен: первое подходящее
// звено отвечает. Новая ошибка — новое звено, остальной код не меняется.
var loginErrors = []link{
	reply(session.ErrBadToken, http.StatusBadRequest, "Это не похоже на токен WB", ""),
	reply(session.ErrTokenExpired, http.StatusUnprocessableEntity, "Срок действия токена истёк",
		"Создайте новый токен в кабинете продавца WB и вставьте его сюда."),
	missingScopes,
	reply(session.ErrTokenRejected, http.StatusUnprocessableEntity, "Wildberries не принял токен",
		"Возможно, токен отозван. Создайте новый в кабинете продавца."),
	warn("login: wb unavailable", reply(session.ErrWBUnavailable, http.StatusBadGateway,
		"Wildberries не ответил на проверку токена", "Попробуйте через пару минут.")),
}

// writeLoginError проводит ошибку по цепочке; если никто не взял — 500 и запись в лог.
func writeLoginError(w http.ResponseWriter, r *http.Request, err error) {
	for _, l := range loginErrors {
		if l(w, r, err) {
			return
		}
	}
	log.L().Error(r.Context(), "login", "err", err)
	problem.Internal(w)
}

// reply — звено для одной ошибки-маркера с фиксированным ответом.
func reply(target error, status int, title, detail string) link {
	return func(w http.ResponseWriter, _ *http.Request, err error) bool {
		if !errors.Is(err, target) {
			return false
		}
		problem.Write(w, status, title, detail)
		return true
	}
}

// warn добавляет к звену запись в лог, когда оно срабатывает.
func warn(msg string, next link) link {
	return func(w http.ResponseWriter, r *http.Request, err error) bool {
		if !next(w, r, err) {
			return false
		}
		log.L().Warn(r.Context(), msg, "err", err)
		return true
	}
}

var scopeTitles = map[string]string{"content": "«Контент»", "feedbacks": "«Вопросы и отзывы»"}

// missingScopes — звено для токена без нужных категорий: называет их по-русски.
func missingScopes(w http.ResponseWriter, _ *http.Request, err error) bool {
	var missing *session.MissingScopesError
	if !errors.As(err, &missing) {
		return false
	}
	names := make([]string, 0, len(missing.Missing))
	for _, m := range missing.Missing {
		if t := scopeTitles[m]; t != "" {
			names = append(names, t)
		} else {
			names = append(names, m)
		}
	}
	problem.Write(w, http.StatusUnprocessableEntity, "Токену не хватает категорий",
		"Создайте токен с категориями "+strings.Join(names, " и ")+".")
	return true
}
