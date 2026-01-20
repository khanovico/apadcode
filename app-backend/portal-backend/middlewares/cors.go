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

	if frontendURL := os.Getenv("PORTAL_FRONTEND_URL"); frontendURL != "" {
		origins = append(origins, frontendURL)
	} else {
		log4v.Error("PORTAL_FRONTEND_URL environment variable is not set")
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
