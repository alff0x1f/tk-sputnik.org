package admin

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/jackc/pgx/v5"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
	"github.com/alff0x1f/tk-sputnik.org/internal/clubtime"
	"github.com/alff0x1f/tk-sputnik.org/internal/db"
)

const (
	usersPath = "/admin/users/"
	// maxFormSize is much more than the limits of the fields, so a long text gets a message and not an error page.
	maxFormSize = 64 << 10
)

type handler struct {
	log *slog.Logger
	db  DB
}

type userList struct {
	members     []member
	count       int
	search      string
	page, pages int
	today       time.Time
	// canSetRoles is true for the owner.
	canSetRoles bool
}

func (h handler) users(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	page, ok := parsePage(query.Get("page"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	user, _ := auth.CurrentUser(r.Context())
	list := userList{
		search:      cleanLine(query.Get("q")),
		page:        page,
		today:       clubtime.Now(),
		canSetRoles: user.Role == auth.RoleOwner,
	}
	var err error
	if list.count, err = countMembers(r.Context(), h.db, list.search); err != nil {
		h.fail(w, r, err)
		return
	}
	list.pages = max(1, (list.count+pageSize-1)/pageSize)
	if page > list.pages {
		http.NotFound(w, r)
		return
	}
	if list.members, err = listMembers(r.Context(), h.db, list.search, page); err != nil {
		h.fail(w, r, err)
		return
	}
	templ.Handler(usersPage(list)).ServeHTTP(w, r)
}

func (h handler) setRole(w http.ResponseWriter, r *http.Request) {
	if user, _ := auth.CurrentUser(r.Context()); user.Role != auth.RoleOwner {
		http.NotFound(w, r)
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if !parseForm(w, r) {
		return
	}
	role := auth.Role(r.PostForm.Get("role"))
	if role != auth.RoleAdmin && role != auth.RoleMember {
		http.Error(w, "Такую роль назначить нельзя.", http.StatusBadRequest)
		return
	}
	if err := setRole(r.Context(), h.db, id, role); err != nil {
		h.fail(w, r, fmt.Errorf("set role: %w", err))
		return
	}
	page, ok := parsePage(r.PostForm.Get("page"))
	if !ok {
		page = 1
	}
	http.Redirect(w, r, usersURL(cleanLine(r.PostForm.Get("q")), page), http.StatusSeeOther)
}

// finish answers after a change. Another person can delete the object at the same moment, then the error is pgx.ErrNoRows.
func (h handler) finish(w http.ResponseWriter, r *http.Request, next string, err error) {
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		http.NotFound(w, r)
	case err != nil:
		h.fail(w, r, err)
	default:
		http.Redirect(w, r, next, http.StatusSeeOther)
	}
}

func (h handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	h.log.ErrorContext(r.Context(), "admin failed", "error", err)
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

func parsePage(value string) (int, bool) {
	if value == "" {
		return 1, true
	}
	page, err := strconv.Atoi(value)
	return page, err == nil && page > 0
}

func cleanLine(value string) string { return strings.TrimSpace(db.CleanText(value)) }

func usersURL(search string, page int) string {
	query := url.Values{}
	if search != "" {
		query.Set("q", search)
	}
	if page > 1 {
		query.Set("page", strconv.Itoa(page))
	}
	if len(query) == 0 {
		return usersPath
	}
	return usersPath + "?" + query.Encode()
}

// formatVisit compares calendar days, so the time zones of the arguments do not matter.
func formatVisit(visit *time.Time, today time.Time) string {
	if visit == nil {
		return "—"
	}
	switch day := visit.Format(time.DateOnly); day {
	case today.Format(time.DateOnly):
		return "сегодня"
	case today.AddDate(0, 0, -1).Format(time.DateOnly):
		return "вчера"
	}
	return clubtime.FormatDate(*visit)
}
