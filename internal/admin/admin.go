// Package admin serves the closed section for the owner and the admins.
package admin

import (
	"log/slog"
	"net/http"

	"github.com/go-pkgz/routegroup"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
)

// Routes puts the whole section behind onlyAdmins. Register new pages on mux, not on router.
// The router must load the user, but must not check the origin: a guest gets 404 for any request.
func Routes(router *routegroup.Bundle, log *slog.Logger, db DB) {
	h := handler{log, db}
	mux := http.NewServeMux()
	toUsers := http.RedirectHandler(usersPath, http.StatusSeeOther)
	mux.Handle("GET /admin", toUsers)
	mux.Handle("GET /admin/{$}", toUsers)
	mux.HandleFunc("GET "+usersPath+"{$}", h.users)
	mux.HandleFunc("POST "+usersPath+"{id}/role/{$}", h.setRole)
	mux.HandleFunc("GET "+channelsPath+"{$}", h.channels)
	mux.HandleFunc("GET "+channelsPath+"new", h.newChannel)
	mux.HandleFunc("POST "+channelsPath+"new", h.createChannel)
	mux.HandleFunc("GET "+channelsPath+"{id}/edit", h.editChannel)
	mux.HandleFunc("POST "+channelsPath+"{id}/edit", h.updateChannel)
	mux.HandleFunc("POST "+channelsPath+"{id}/up", h.moveChannel(up))
	mux.HandleFunc("POST "+channelsPath+"{id}/down", h.moveChannel(down))
	mux.HandleFunc("POST "+channelsPath+"{id}/hide", h.hideChannel(true))
	mux.HandleFunc("POST "+channelsPath+"{id}/show", h.hideChannel(false))
	mux.HandleFunc("POST "+channelsPath+"{id}/menu", h.setDefaultMenu)
	mux.HandleFunc("GET "+groupsPath+"{$}", h.groups)
	mux.HandleFunc("POST "+groupsPath+"{$}", h.createGroup)
	mux.HandleFunc("GET "+groupsPath+"{id}/{$}", h.group)
	mux.HandleFunc("POST "+groupsPath+"{id}/{$}", h.renameGroup)
	mux.HandleFunc("POST "+groupsPath+"{id}/delete", h.deleteGroup)
	mux.HandleFunc("POST "+groupsPath+"{id}/members", h.addMember)
	mux.HandleFunc("POST "+groupsPath+"{id}/members/{user}/remove", h.removeMember)
	mux.HandleFunc("GET "+topicsPath+"{$}", h.deletedTopics)

	section := onlyAdmins(http.NewCrossOriginProtection().Handler(mux))
	router.Handle("/admin", section)
	router.Handle("/admin/", section)
}

func onlyAdmins(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if user, ok := auth.CurrentUser(r.Context()); !ok || !user.IsAdmin() {
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
