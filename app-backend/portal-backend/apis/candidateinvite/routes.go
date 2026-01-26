package candidateinvite

import (
	"net/http"

	"github.com/gorilla/mux"

	"github.com/apadlab/portal-backend/middlewares"
	"github.com/apadlab/portal-backend/models/permissions"
)

func RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/tests/{testId}/invites", ListCandidateInvitesHandler).Methods("GET")
	r.Handle("/tests/{testId}/invites", middlewares.RequirePermission(permissions.TestEdit)(http.HandlerFunc(CreateCandidateInvitesHandler))).Methods("POST")
}
