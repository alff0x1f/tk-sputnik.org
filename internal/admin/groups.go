package admin

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"unicode/utf8"

	"github.com/a-h/templ"
	"github.com/jackc/pgx/v5"

	"github.com/alff0x1f/tk-sputnik.org/internal/ui"
)

const (
	groupsPath    = "/admin/groups/"
	maxNameLength = 40
)

type groupList struct {
	groups []group
	// name is the typed name of the new group.
	name   string
	errors ui.FormErrors
}

type groupView struct {
	group    group
	members  []groupMember
	channels []string
	// name and username are the typed values.
	name, username string
	errors         ui.FormErrors
}

func (h handler) groups(w http.ResponseWriter, r *http.Request) {
	h.showGroups(w, r, http.StatusOK, groupList{})
}

func (h handler) showGroups(w http.ResponseWriter, r *http.Request, status int, list groupList) {
	var err error
	if list.groups, err = listGroups(r.Context(), h.db); err != nil {
		h.fail(w, r, err)
		return
	}
	templ.Handler(groupsPage(list), templ.WithStatus(status)).ServeHTTP(w, r)
}

func (h handler) createGroup(w http.ResponseWriter, r *http.Request) {
	if !parseForm(w, r) {
		return
	}
	name := cleanLine(r.PostForm.Get("name"))
	message := checkName(name)
	if message == "" {
		id, err := insertGroup(r.Context(), h.db, name)
		if err == nil {
			http.Redirect(w, r, groupURL(id), http.StatusSeeOther)
			return
		}
		if !errors.Is(err, errNameTaken) {
			h.fail(w, r, err)
			return
		}
		message = groupNameTaken
	}
	h.showGroups(w, r, http.StatusUnprocessableEntity, groupList{name: name, errors: ui.FormErrors{"name": message}})
}

func (h handler) group(w http.ResponseWriter, r *http.Request) {
	if g, ok := h.loadGroup(w, r); ok {
		h.showGroup(w, r, http.StatusOK, groupView{group: g, name: g.Name})
	}
}

func (h handler) showGroup(w http.ResponseWriter, r *http.Request, status int, view groupView) {
	var err error
	if view.members, err = listGroupMembers(r.Context(), h.db, view.group.ID); err != nil {
		h.fail(w, r, err)
		return
	}
	if view.channels, err = listGroupChannels(r.Context(), h.db, view.group.ID); err != nil {
		h.fail(w, r, err)
		return
	}
	templ.Handler(groupPage(view), templ.WithStatus(status)).ServeHTTP(w, r)
}

func (h handler) renameGroup(w http.ResponseWriter, r *http.Request) {
	g, ok := h.loadGroup(w, r)
	if !ok || !parseForm(w, r) {
		return
	}
	name := cleanLine(r.PostForm.Get("name"))
	message := checkName(name)
	if message == "" {
		err := renameGroup(r.Context(), h.db, g.ID, name)
		if !errors.Is(err, errNameTaken) {
			h.finish(w, r, groupURL(g.ID), err)
			return
		}
		message = groupNameTaken
	}
	h.showGroup(w, r, http.StatusUnprocessableEntity,
		groupView{group: g, name: name, errors: ui.FormErrors{"name": message}})
}

func (h handler) deleteGroup(w http.ResponseWriter, r *http.Request) {
	g, ok := h.loadGroup(w, r)
	if !ok {
		return
	}
	err := deleteGroup(r.Context(), h.db, g.ID)
	if errors.Is(err, errGroupInUse) {
		h.showGroup(w, r, http.StatusUnprocessableEntity, groupView{group: g, name: g.Name})
		return
	}
	h.finish(w, r, groupsPath, err)
}

func (h handler) addMember(w http.ResponseWriter, r *http.Request) {
	g, ok := h.loadGroup(w, r)
	if !ok || !parseForm(w, r) {
		return
	}
	username := cleanLine(r.PostForm.Get("username"))
	message := "Введите никнейм"
	if username != "" {
		err := addGroupMember(r.Context(), h.db, g.ID, username)
		if !errors.Is(err, errUnknownUser) {
			h.finish(w, r, groupURL(g.ID), err)
			return
		}
		message = "Такого пользователя нет"
	}
	h.showGroup(w, r, http.StatusUnprocessableEntity,
		groupView{group: g, name: g.Name, username: username, errors: ui.FormErrors{"username": message}})
}

func (h handler) removeMember(w http.ResponseWriter, r *http.Request) {
	g, ok := h.loadGroup(w, r)
	if !ok {
		return
	}
	userID, err := strconv.ParseInt(r.PathValue("user"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	h.finish(w, r, groupURL(g.ID), removeGroupMember(r.Context(), h.db, g.ID, userID))
}

// loadGroup answers the request itself and returns false if there is no such group.
func (h handler) loadGroup(w http.ResponseWriter, r *http.Request) (group, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return group{}, false
	}
	g, err := findGroup(r.Context(), h.db, id)
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return group{}, false
	}
	if err != nil {
		h.fail(w, r, fmt.Errorf("find group: %w", err))
		return group{}, false
	}
	return g, true
}

const groupNameTaken = "Такая группа уже есть"

// checkName returns an empty string for a correct name.
func checkName(name string) string {
	if name == "" {
		return "Введите название"
	}
	return checkLength(name, maxNameLength)
}

func checkLength(value string, limit int) string {
	if utf8.RuneCountInString(value) > limit {
		return fmt.Sprintf("Можно не больше %d символов", limit)
	}
	return ""
}

func groupURL(id int64) string { return groupsPath + strconv.FormatInt(id, 10) + "/" }
