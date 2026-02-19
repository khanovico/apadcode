package candidateinvite

import (
	"net/http"

	"github.com/gorilla/mux"

	"github.com/apadlab/portal-backend/middlewares"
	"github.com/apadlab/portal-backend/models/permissions"
)

func RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/tests/{testId}/invites", ListCandidateInvitesHandler).Methods("GET")
	r.HandleFunc("/tests/{testId}/invites/{inviteId}/process", GetCandidateInviteInterviewProcessHandler).Methods("GET")
	r.Handle("/tests/{testId}/invites", middlewares.RequirePermission(permissions.TestManage)(http.HandlerFunc(CreateCandidateInvitesHandler))).Methods("POST")
	r.Handle("/tests/{testId}/invites/{inviteId}/cancel", middlewares.RequirePermission(permissions.TestManage)(http.HandlerFunc(CancelCandidateInviteHandler))).Methods("POST")
}

func RegisterPublicRoutes(r *mux.Router) {
	sub := r.PathPrefix("/api/v1/candidate-invites").Subrouter()
	sub.HandleFunc("/session", GetCandidateInviteSessionHandler).Methods("GET")
	sub.HandleFunc("/session/test", GetCandidateInviteTestHandler).Methods("GET")
	sub.HandleFunc("/session/problems/{problemId}", GetCandidateInviteProblemHandler).Methods("GET")
	sub.HandleFunc("/{inviteCode}", GetCandidateInviteHandler).Methods("GET")
	sub.HandleFunc("/{inviteCode}/join", JoinCandidateInviteHandler).Methods("POST")
}
