// Package auth handles registration, login and sessions.
package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/a-h/templ"
	"github.com/go-pkgz/routegroup"
	"github.com/jackc/pgx/v5"
)

const (
	cookieName        = "session"
	maxFormSize       = 8 << 10
	maxUsernameLength = 30
	minPasswordLength = 8
	maxPasswordLength = 128
)

var usernamePattern = regexp.MustCompile(`^[\p{L}\p{Nd}]+([ ._-][\p{L}\p{Nd}]+)*$`)

type (
	userKey       struct{}
	loadFailedKey struct{}
)

type handler struct {
	log *slog.Logger
	db  DB
}

func Routes(router *routegroup.Bundle, log *slog.Logger, db DB) {
	h := handler{log, db}
	router.HandleFunc("POST /login/{$}", h.login)
	router.HandleFunc("POST /register/{$}", h.register)
	router.HandleFunc("POST /logout/{$}", h.logout)
}

// CurrentUser returns the user that LoadUser put into the context.
func CurrentUser(ctx context.Context) (User, bool) {
	user, ok := ctx.Value(userKey{}).(User)
	return user, ok
}

// LoadFailed tells that LoadUser could not read the session, so a member looks like a guest in this request.
func LoadFailed(ctx context.Context) bool { return ctx.Value(loadFailedKey{}) != nil }

// LoadUser reads the session cookie. The page still opens for a guest if the database fails.
func LoadUser(log *slog.Logger, db DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "private, no-cache")
			if cookie, err := r.Cookie(cookieName); err == nil {
				session, err := loadSession(r.Context(), db, cookie.Value)
				switch {
				case err == nil:
					r = r.WithContext(context.WithValue(r.Context(), userKey{}, session.user))
					if time.Until(session.expiresAt) < sessionLifetime-renewInterval {
						if err := renewSession(r.Context(), db, cookie.Value); err != nil {
							log.ErrorContext(r.Context(), "renew session", "error", err)
						} else {
							setCookie(w, r, cookie.Value, int(sessionLifetime.Seconds()))
						}
					}
					if r.Method == http.MethodGet && !session.visitedToday {
						if err := recordVisit(r.Context(), db, session.user.ID); err != nil {
							log.ErrorContext(r.Context(), "record visit", "error", err)
						}
					}
				case !errors.Is(err, pgx.ErrNoRows):
					log.ErrorContext(r.Context(), "load session", "error", err)
					r = r.WithContext(context.WithValue(r.Context(), loadFailedKey{}, true))
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (h handler) login(w http.ResponseWriter, r *http.Request) {
	if !parseForm(w, r) {
		return
	}
	username := strings.TrimSpace(r.PostForm.Get("username"))
	reject := func(message string) {
		templ.Handler(loginForm(username, message), templ.WithStatus(http.StatusUnprocessableEntity)).ServeHTTP(w, r)
	}
	password := r.PostForm.Get("password")
	if username == "" || password == "" {
		reject("Введите никнейм и пароль.")
		return
	}
	// PostgreSQL text cannot hold these values, so the query would fail.
	if !utf8.ValidString(username) || strings.ContainsRune(username, 0) {
		reject("Неверный никнейм или пароль.")
		return
	}
	id, err := verifyUser(r.Context(), h.db, username, password)
	if errors.Is(err, errWrongCredentials) {
		reject("Неверный никнейм или пароль.")
		return
	}
	if err != nil {
		h.fail(w, r, "login", err)
		return
	}
	h.startSession(w, r, id)
}

func (h handler) register(w http.ResponseWriter, r *http.Request) {
	if !parseForm(w, r) {
		return
	}
	username := strings.TrimSpace(r.PostForm.Get("username"))
	reject := func(message string) {
		templ.Handler(registerForm(username, message), templ.WithStatus(http.StatusUnprocessableEntity)).ServeHTTP(w, r)
	}
	password := r.PostForm.Get("password")
	if message := validate(username, password); message != "" {
		reject(message)
		return
	}
	// People do not see this field, but simple bots fill it.
	if r.PostForm.Get("website") != "" {
		reject("Не удалось создать аккаунт. Отключите автозаполнение и попробуйте ещё раз.")
		return
	}
	id, err := createUser(r.Context(), h.db, username, password)
	if errors.Is(err, errUsernameTaken) {
		reject("Этот никнейм уже занят. Выберите другой.")
		return
	}
	if err != nil {
		h.fail(w, r, "register", err)
		return
	}
	h.startSession(w, r, id)
}

func (h handler) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(cookieName); err == nil {
		if err := deleteSession(r.Context(), h.db, cookie.Value); err != nil {
			h.fail(w, r, "logout", err)
			return
		}
	}
	setCookie(w, r, "", -1)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h handler) startSession(w http.ResponseWriter, r *http.Request, userID int64) {
	token, err := createSession(r.Context(), h.db, userID)
	if err != nil {
		h.fail(w, r, "start session", err)
		return
	}
	if err := recordVisit(r.Context(), h.db, userID); err != nil {
		h.log.ErrorContext(r.Context(), "record visit", "error", err)
	}
	setCookie(w, r, token, int(sessionLifetime.Seconds()))
	w.WriteHeader(http.StatusNoContent)
}

func (h handler) fail(w http.ResponseWriter, r *http.Request, action string, err error) {
	h.log.ErrorContext(r.Context(), "auth failed", "action", action, "error", err)
	http.Error(w, "Ошибка сервера. Попробуйте позже.", http.StatusInternalServerError)
}

func parseForm(w http.ResponseWriter, r *http.Request) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxFormSize)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Не удалось прочитать форму.", http.StatusBadRequest)
		return false
	}
	return true
}

func validate(username, password string) string {
	switch {
	case username == "":
		return "Введите никнейм."
	case utf8.RuneCountInString(username) > maxUsernameLength:
		return "Никнейм слишком длинный. Можно не больше 30 символов."
	case !usernamePattern.MatchString(username):
		return "В никнейме можно использовать буквы и цифры, а между ними пробел, точку, дефис или подчёркивание."
	case utf8.RuneCountInString(password) < minPasswordLength:
		return "Пароль слишком короткий. Нужно не меньше 8 символов."
	case utf8.RuneCountInString(password) > maxPasswordLength:
		return "Пароль слишком длинный. Можно не больше 128 символов."
	}
	return ""
}

func setCookie(w http.ResponseWriter, r *http.Request, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure depends on the request
		Name:     cookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		// Safari drops Secure cookies on http://127.0.0.1, so plain HTTP gets a cookie without this flag.
		Secure:   r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
		SameSite: http.SameSiteLaxMode,
	})
}
