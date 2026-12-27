package admin

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
	"github.com/alff0x1f/tk-sputnik.org/internal/clubtime"
)

const (
	usersPath   = "/admin/users/"
	maxFormSize = 8 << 10
)

var monthNames = [...]string{"янв", "фев", "мар", "апр", "мая", "июн", "июл", "авг", "сен", "окт", "ноя", "дек"}

var roleNames = map[auth.Role]string{
	auth.RoleOwner:  "Владелец",
	auth.RoleAdmin:  "Админ",
	auth.RoleMember: "Участник",
}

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
		search:      cleanSearch(query.Get("q")),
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
	r.Body = http.MaxBytesReader(w, r.Body, maxFormSize)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Не удалось прочитать форму.", http.StatusBadRequest)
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
	http.Redirect(w, r, usersURL(cleanSearch(r.PostForm.Get("q")), page), http.StatusSeeOther)
}

func (h handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	h.log.ErrorContext(r.Context(), "admin failed", "error", err)
	http.Error(w, "Ошибка сервера. Попробуйте позже.", http.StatusInternalServerError)
}

func parsePage(value string) (int, bool) {
	if value == "" {
		return 1, true
	}
	page, err := strconv.Atoi(value)
	return page, err == nil && page > 0
}

// cleanSearch replaces the bytes that PostgreSQL text cannot hold, so the search finds nobody instead of failing.
func cleanSearch(value string) string {
	const replacement = "\uFFFD"
	return strings.TrimSpace(strings.ReplaceAll(strings.ToValidUTF8(value, replacement), "\x00", replacement))
}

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

func formatDate(t time.Time) string {
	return fmt.Sprintf("%d %s %d", t.Day(), monthNames[t.Month()-1], t.Year())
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
	return formatDate(*visit)
}
