package tests

import (
	"net/http"

	"github.com/gorilla/mux"

	"github.com/apadlab/portal-backend/middlewares"
	"github.com/apadlab/portal-backend/models/permissions"
)

func RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/tests", listTestsHandler).Methods("GET")
	r.Handle("/tests", middlewares.RequirePermission(permissions.TestEdit)(http.HandlerFunc(createTestHandler))).Methods("POST")
	r.HandleFunc("/tests/{testId}", getTestHandler).Methods("GET")
	r.Handle("/tests/{testId}/delete-check", middlewares.RequirePermission(permissions.TestEdit)(http.HandlerFunc(getTestDeleteGuardHandler))).Methods("GET")
	r.Handle("/tests/{testId}", middlewares.RequirePermission(permissions.TestEdit)(http.HandlerFunc(updateTestHandler))).Methods("PUT")
	r.Handle("/tests/{testId}", middlewares.RequirePermission(permissions.TestEdit)(http.HandlerFunc(deleteTestHandler))).Methods("DELETE")
	r.HandleFunc("/test-config", getTestConfigHandler).Methods("GET")
	r.Handle("/test-config/voice-preview", middlewares.RequirePermission(permissions.TestEdit)(http.HandlerFunc(getAIVoicePreviewHandler))).Methods("GET")
	r.Handle("/test-config", middlewares.RequirePermission(permissions.TestEdit)(http.HandlerFunc(updateTestConfigHandler))).Methods("PUT")
}
