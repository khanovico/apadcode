package workspaces

import (
	"github.com/gorilla/mux"

	"github.com/apadlab/portal-backend/apis/candidateinvite"
	"github.com/apadlab/portal-backend/apis/invites"
	"github.com/apadlab/portal-backend/apis/members"
	"github.com/apadlab/portal-backend/apis/problems"
	"github.com/apadlab/portal-backend/apis/tests"
	"github.com/apadlab/portal-backend/middlewares"
)

func RegisterRoutes(router *mux.Router) {
	r := router.PathPrefix("/api/v1/workspaces").Subrouter()
	r.Use(middlewares.Auth)
	r.HandleFunc("", listWorkspacesHandler).Methods("GET")
	r.HandleFunc("", createWorkspaceHandler).Methods("POST")

	withWorkspace := r.PathPrefix("/{workspaceId}").Subrouter()
	withWorkspace.Use(middlewares.RequireWorkspace("workspaceId"))

	members.RegisterRoutes(withWorkspace)
	invites.RegisterRoutes(withWorkspace)
	problems.RegisterRoutes(withWorkspace)
	tests.RegisterRoutes(withWorkspace)
	candidateinvite.RegisterRoutes(withWorkspace)
}
