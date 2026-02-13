package problems

import (
	"net/http"

	"github.com/gorilla/mux"

	"github.com/apadlab/portal-backend/middlewares"
	"github.com/apadlab/portal-backend/models/permissions"
)

func RegisterRoutes(r *mux.Router) {
	r.Handle("/problems", middlewares.RequirePermission(permissions.ContentEdit)(http.HandlerFunc(createProblemHandler))).Methods("POST")
	r.HandleFunc("/problems", listProblemsHandler).Methods("GET")
	r.HandleFunc("/problems/{problemId}", getProblemHandler).Methods("GET")
	r.Handle("/problems/{problemId}/delete-check", middlewares.RequirePermission(permissions.ContentEdit)(http.HandlerFunc(getProblemDeleteGuardHandler))).Methods("GET")
	r.Handle("/problems/{problemId}", middlewares.RequirePermission(permissions.ContentEdit)(http.HandlerFunc(updateProblemHandler))).Methods("PUT")
	r.Handle("/problems/{problemId}", middlewares.RequirePermission(permissions.ContentEdit)(http.HandlerFunc(deleteProblemHandler))).Methods("DELETE")
	r.Handle("/problems/{problemId}/publish", middlewares.RequirePermission(permissions.ContentEdit)(http.HandlerFunc(publishProblemHandler))).Methods("PUT")
	r.Handle("/problems/{problemId}/versions", middlewares.RequirePermission(permissions.ContentEdit)(http.HandlerFunc(createProblemVersionHandler))).Methods("POST")
}
