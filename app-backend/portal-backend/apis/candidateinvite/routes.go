package candidateinvite

import (
	"net/http"

	"github.com/gorilla/mux"

	"github.com/apadlab/portal-backend/middlewares"
	"github.com/apadlab/portal-backend/models/permissions"
)

func RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/tests/{testId}/invites", ListCandidateInvitesHandler).Methods("GET")
	r.Handle("/tests/{testId}/invites", middlewares.RequirePermission(permissions.TestManage)(http.HandlerFunc(CreateCandidateInvitesHandler))).Methods("POST")
	r.Handle("/tests/{testId}/invites/{inviteId}/cancel", middlewares.RequirePermission(permissions.TestManage)(http.HandlerFunc(CancelCandidateInviteHandler))).Methods("POST")
}
