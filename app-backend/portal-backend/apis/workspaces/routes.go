package workspaces

import (
	"net/http"

	"github.com/gorilla/mux"

	"github.com/apadlab/portal-backend/apis/candidateinvite"
	"github.com/apadlab/portal-backend/apis/dashboard"
	"github.com/apadlab/portal-backend/apis/invites"
	"github.com/apadlab/portal-backend/apis/members"
	"github.com/apadlab/portal-backend/apis/problems"
	"github.com/apadlab/portal-backend/apis/tests"
	"github.com/apadlab/portal-backend/middlewares"
	"github.com/apadlab/portal-backend/models/permissions"
)

func RegisterRoutes(router *mux.Router) {
	r := router.PathPrefix("/api/v1/workspaces").Subrouter()
	r.Use(middlewares.Auth)
	r.HandleFunc("", listWorkspacesHandler).Methods("GET")
	r.HandleFunc("", createWorkspaceHandler).Methods("POST")

	withWorkspace := r.PathPrefix("/{workspaceId}").Subrouter()
	withWorkspace.Use(middlewares.RequireWorkspace("workspaceId"))
	withWorkspace.HandleFunc("", getWorkspaceHandler).Methods("GET")
	withWorkspace.Handle("", middlewares.RequirePermission(permissions.WorkspaceManage)(http.HandlerFunc(updateWorkspaceHandler))).Methods("PUT")
	withWorkspace.HandleFunc("/logo", getWorkspaceLogoHandler).Methods("GET")
	withWorkspace.Handle("/logo", middlewares.RequirePermission(permissions.WorkspaceManage)(http.HandlerFunc(uploadWorkspaceLogoHandler))).Methods("POST")
	withWorkspace.Handle("/logo", middlewares.RequirePermission(permissions.WorkspaceManage)(http.HandlerFunc(deleteWorkspaceLogoHandler))).Methods("DELETE")

	members.RegisterRoutes(withWorkspace)
	invites.RegisterRoutes(withWorkspace)
	dashboard.RegisterRoutes(withWorkspace)
	problems.RegisterRoutes(withWorkspace)
	tests.RegisterRoutes(withWorkspace)
	candidateinvite.RegisterRoutes(withWorkspace)
}
