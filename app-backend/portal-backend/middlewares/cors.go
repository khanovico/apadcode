package middlewares

import (
	"net/http"
	"os"
	"strings"

	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/gorilla/handlers"
)

// normalizeOrigin removes trailing slashes from origin URLs
func normalizeOrigin(url string) string {
	return strings.TrimSuffix(url, "/")
}

func CORS() func(http.Handler) http.Handler {
	origins := []string{
		"http://localhost:5173",
		"http://localhost:3000",
		"http://localhost:8550",
	}

	if portalFrontendURL := os.Getenv("PORTAL_FRONTEND_URL"); portalFrontendURL != "" {
		normalizedURL := normalizeOrigin(portalFrontendURL)
		log4v.Info("PORTAL_FRONTEND_URL environment variable is set to ", portalFrontendURL, " (normalized to ", normalizedURL, ")")
		origins = append(origins, normalizedURL)
	} else {
		log4v.Error("PORTAL_FRONTEND_URL environment variable is not set")
	}

	if panelFrontendURL := os.Getenv("PANEL_FRONTEND_URL"); panelFrontendURL != "" {
		normalizedURL := normalizeOrigin(panelFrontendURL)
		log4v.Info("PANEL_FRONTEND_URL environment variable is set to ", panelFrontendURL, " (normalized to ", normalizedURL, ")")
		origins = append(origins, normalizedURL)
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
