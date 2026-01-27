package middlewares

import (
	"net/http"
	"os"

	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/gorilla/handlers"
)

func CORS() func(http.Handler) http.Handler {
	origins := []string{
		"http://localhost:5173",
		"http://localhost:3000",
		"http://localhost:8550",
	}

	if portalFrontendURL := os.Getenv("PORTAL_FRONTEND_URL"); portalFrontendURL != "" {
		origins = append(origins, portalFrontendURL)
	} else {
		log4v.Error("PORTAL_FRONTEND_URL environment variable is not set")
	}

	if panelFrontendURL := os.Getenv("PANEL_FRONTEND_URL"); panelFrontendURL != "" {
		origins = append(origins, panelFrontendURL)
	} else {
		log4v.Error("PANEL_FRONTEND_URL environment variable is not set")
	}

	allowedOrigins := handlers.AllowedOrigins(origins)

	allowedMethods := handlers.AllowedMethods([]string{
		"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH",
	})

	allowedHeaders := handlers.AllowedHeaders([]string{
		"Content-Type", "Authorization", "X-Requested-With",
	})

	return handlers.CORS(allowedOrigins, allowedMethods, allowedHeaders)
}
