package members

import (
	"net/http"

	"github.com/gorilla/mux"

	"github.com/apadlab/portal-backend/middlewares"
	"github.com/apadlab/portal-backend/models/permissions"
)

func RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/members", listMembersHandler).Methods("GET")
	r.Handle("/members/roles", middlewares.RequirePermission(permissions.MemberRemove)(http.HandlerFunc(listMemberRolesHandler))).Methods("GET")
	r.Handle("/members/{memberId}/role", middlewares.RequirePermission(permissions.MemberRemove)(http.HandlerFunc(updateMemberRoleHandler))).Methods("PUT")
	r.Handle("/members/{memberId}/status", middlewares.RequirePermission(permissions.MemberRemove)(http.HandlerFunc(updateMemberStatusHandler))).Methods("PUT")
	r.Handle("/members/{memberId}", middlewares.RequirePermission(permissions.MemberRemove)(http.HandlerFunc(removeMemberHandler))).Methods("DELETE")
}
