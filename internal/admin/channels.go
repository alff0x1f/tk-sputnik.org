package admin

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/jackc/pgx/v5"

	"github.com/alff0x1f/tk-sputnik.org/internal/ui"
)

const (
	channelsPath         = "/admin/channels/"
	maxDescriptionLength = 200
)

var lineBreaks = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// channelForm keeps the values as the person typed them.
type channelForm struct {
	name, description string
	// audience is audienceAll, audienceMembers or the ID of a group.
	audience string
	// oldAudience is the audience of the channel when the form was opened. It is empty for a new channel.
	oldAudience string
	groups      []group
	errors      ui.FormErrors
}

func channelFormOf(c channel) channelForm {
	f := channelForm{name: c.Name, description: c.Description, audience: c.Audience}
	if c.GroupID != nil {
		f.audience = formatID(*c.GroupID)
	}
	f.oldAudience = f.audience
	return f
}

func readChannelForm(values url.Values) channelForm {
	return channelForm{
		name:        cleanLine(values.Get("name")),
		description: lineBreaks.Replace(cleanLine(values.Get("description"))),
		audience:    cleanLine(values.Get("audience")),
		oldAudience: cleanLine(values.Get("old_audience")),
	}
}

// validate fills the errors. The channel is correct only if there are none.
func (f *channelForm) validate() channel {
	f.errors = ui.FormErrors{}
	if message := checkName(f.name); message != "" {
		f.errors["name"] = message
	}
	if message := checkLength(f.description, maxDescriptionLength); message != "" {
		f.errors["description"] = message
	}
	c := channel{Name: f.name, Description: f.description, Audience: f.audience}
	if !f.audienceKnown() {
		f.errors["audience"] = unknownAudience
	} else if i := f.groupIndex(); i >= 0 {
		c.Audience, c.GroupID = audienceGroup, &f.groups[i].ID
	}
	return c
}

func (f *channelForm) groupIndex() int {
	return slices.IndexFunc(f.groups, func(g group) bool { return formatID(g.ID) == f.audience })
}

// audienceKnown is false if the group was deleted while the form was open.
func (f *channelForm) audienceKnown() bool {
	return f.audience == audienceAll || f.audience == audienceMembers || f.groupIndex() >= 0
}

func (h handler) channels(w http.ResponseWriter, r *http.Request) {
	channels, err := listChannels(r.Context(), h.db)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	templ.Handler(channelsPage(channels)).ServeHTTP(w, r)
}

func (h handler) newChannel(w http.ResponseWriter, r *http.Request) {
	h.showChannelForm(w, r, http.StatusOK, newChannelTitle, channelForm{audience: audienceAll})
}

func (h handler) createChannel(w http.ResponseWriter, r *http.Request) {
	h.saveChannel(w, r, newChannelTitle, insertChannel)
}

func (h handler) editChannel(w http.ResponseWriter, r *http.Request) {
	if c, ok := h.loadChannel(w, r); ok {
		h.showChannelForm(w, r, http.StatusOK, editChannelTitle, channelFormOf(c))
	}
}

func (h handler) updateChannel(w http.ResponseWriter, r *http.Request) {
	old, ok := h.loadChannel(w, r)
	if !ok {
		return
	}
	h.saveChannel(w, r, editChannelTitle, func(ctx context.Context, db DB, c channel) error {
		if r.PostForm.Get("old_audience") != channelFormOf(old).audience {
			return errAudienceChanged
		}
		return updateChannel(ctx, db, old, c)
	})
}

func (h handler) saveChannel(w http.ResponseWriter, r *http.Request, title string, save func(context.Context, DB, channel) error) {
	if !parseForm(w, r) {
		return
	}
	f := readChannelForm(r.PostForm)
	var err error
	if f.groups, err = listGroups(r.Context(), h.db); err != nil {
		h.fail(w, r, err)
		return
	}
	c := f.validate()
	if len(f.errors) == 0 {
		err := save(r.Context(), h.db, c)
		switch {
		case errors.Is(err, errNameTaken):
			f.errors["name"] = "Такой канал уже есть"
		case errors.Is(err, errUnknownGroup):
			f.errors["audience"] = unknownAudience
		case errors.Is(err, errAudienceChanged):
			// An old form must not open a channel that another admin closed.
			current, ok := h.loadChannel(w, r)
			if !ok {
				return
			}
			audience := channelFormOf(current).audience
			if f.audience == f.oldAudience {
				f.audience = audience
			}
			f.oldAudience = audience
			f.errors["audience"] = "Пока форма была открыта, изменилось, кто видит канал. Проверьте выбор и сохраните ещё раз"
		default:
			h.finish(w, r, channelsPath, err)
			return
		}
	}
	h.showChannelForm(w, r, http.StatusUnprocessableEntity, title, f)
}

// showChannelForm reads the groups again, because one of them can be the cause of the error.
func (h handler) showChannelForm(w http.ResponseWriter, r *http.Request, status int, title string, f channelForm) {
	var err error
	if f.groups, err = listGroups(r.Context(), h.db); err != nil {
		h.fail(w, r, err)
		return
	}
	templ.Handler(channelFormPage(title, f), templ.WithStatus(status)).ServeHTTP(w, r)
}

func (h handler) moveChannel(direction int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if c, ok := h.loadChannel(w, r); ok {
			h.finish(w, r, channelsPath, moveChannel(r.Context(), h.db, c.ID, direction))
		}
	}
}

func (h handler) hideChannel(hidden bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if c, ok := h.loadChannel(w, r); ok {
			h.finish(w, r, channelsPath, hideChannel(r.Context(), h.db, c.ID, hidden))
		}
	}
}

func (h handler) setDefaultMenu(w http.ResponseWriter, r *http.Request) {
	c, ok := h.loadChannel(w, r)
	if !ok || !parseForm(w, r) {
		return
	}
	inMenu, ok := ui.ReadMenuSwitch(r.PostForm)
	if !ok {
		http.Error(w, "Не удалось прочитать форму.", http.StatusBadRequest)
		return
	}
	h.finish(w, r, channelsPath, setDefaultMenu(r.Context(), h.db, c.ID, inMenu))
}

// loadChannel answers the request itself and returns false if there is no such channel.
func (h handler) loadChannel(w http.ResponseWriter, r *http.Request) (channel, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return channel{}, false
	}
	c, err := findChannel(r.Context(), h.db, id)
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return channel{}, false
	}
	if err != nil {
		h.fail(w, r, fmt.Errorf("find channel: %w", err))
		return channel{}, false
	}
	return c, true
}

const (
	newChannelTitle  = "Новый канал"
	editChannelTitle = "Изменить канал"
	unknownAudience  = "Такой группы нет. Выберите, кто видит канал"
)

func (c channel) audienceName() string {
	switch c.Audience {
	case audienceAll:
		return "Все"
	case audienceMembers:
		return "Только участники"
	}
	return "Группа «" + c.GroupName + "»"
}

func channelURL(id int64) string { return channelsPath + formatID(id) + "/" }

func formatID(id int64) string { return strconv.FormatInt(id, 10) }
