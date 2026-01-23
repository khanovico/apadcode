package tests

import (
	"net/http"

	"github.com/gorilla/mux"

	"github.com/apadlab/portal-backend/middlewares"
	"github.com/apadlab/portal-backend/models/permissions"
)

func RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/tests/config", getTestConfigHandler).Methods("GET")
	r.Handle("/tests/config", middlewares.RequirePermission(permissions.TestEdit)(http.HandlerFunc(updateTestConfigHandler))).Methods("PUT")
}
