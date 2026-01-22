package invites

import (
	"net/http"

	"github.com/gorilla/mux"

	"github.com/apadlab/portal-backend/middlewares"
	"github.com/apadlab/portal-backend/models/permissions"
)

func RegisterRoutes(r *mux.Router) {
	r.Handle("/invites", middlewares.RequirePermission(permissions.MemberInvite)(http.HandlerFunc(createInviteHandler))).Methods("POST")
}
