package dashboard

import (
	"net/http"

	"github.com/gorilla/mux"

	"github.com/apadlab/portal-backend/middlewares"
	"github.com/apadlab/portal-backend/models/permissions"
)

func RegisterRoutes(r *mux.Router) {
	r.Handle(
		"/dashboard/summary",
		middlewares.RequirePermission(permissions.ContentView)(http.HandlerFunc(getDashboardSummaryHandler)),
	).Methods("GET")
	r.Handle(
		"/dashboard/invite-trend",
		middlewares.RequirePermission(permissions.ContentView)(http.HandlerFunc(getDashboardInviteTrendHandler)),
	).Methods("GET")
	r.Handle(
		"/dashboard/insights",
		middlewares.RequirePermission(permissions.ContentView)(http.HandlerFunc(getDashboardInsightsHandler)),
	).Methods("GET")
}
