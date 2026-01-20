package cmd

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/spf13/cobra"

	"github.com/apadlab/portal-backend/middlewares"
	"github.com/apadlab/portal-backend/pkg/ably"
	"github.com/apadlab/portal-backend/pkg/livekit"
	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/pkg/mongo"
	"github.com/apadlab/portal-backend/pkg/openai"
	"github.com/apadlab/portal-backend/pkg/rmq"
)

var rootCmd = &cobra.Command{
	Use:   "portal-backend",
	Short: "Portal Backend Microservice",
	Long:  "Portal Backend Microservice for APAD Lab",
	Run:   runServer,
}

func Execute() error {
	return rootCmd.Execute()
}

func runServer(cmd *cobra.Command, args []string) {
	if err := mongo.Init(); err != nil {
		log4v.Fatalf("Failed to initialize MongoDB: %v", err)
	}

	if err := ably.Init(); err != nil {
		log4v.Fatalf("Failed to initialize Ably: %v", err)
	}

	if err := livekit.Init(); err != nil {
		log4v.Fatalf("Failed to initialize LiveKit: %v", err)
	}

	if err := openai.Init(); err != nil {
		log4v.WithError(err).Warn("Failed to initialize OpenAI (evaluation features will be disabled)")
	}

	rmq.Init()

	port := getEnv("PORTAL_BACKEND_PORT", "8080")

	router := mux.NewRouter()

	router.HandleFunc("/health", healthHandler).Methods("GET")
	router.HandleFunc("/api/v1/status", statusHandler).Methods("GET")

	router.NotFoundHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log4v.WithField("method", r.Method).WithField("path", r.URL.Path).Warn("Route not found")
		http.Error(w, "Route not found", http.StatusNotFound)
	})

	// Apply CORS middleware
	corsHandler := middlewares.CORS()(router)

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      corsHandler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log4v.Infof("Server starting on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log4v.Fatalf("Server failed to start: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log4v.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log4v.Fatalf("Server forced to shutdown: %v", err)
	}

	if err := mongo.Close(); err != nil {
		log4v.WithError(err).Error("Error closing MongoDB connection")
	}

	ably.Close()

	if err := rmq.Close(); err != nil {
		log4v.WithError(err).Error("Error closing RabbitMQ connection")
	}

	log4v.Info("Server exited")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status":"healthy","timestamp":"%s"}`, time.Now().UTC().Format(time.RFC3339))
}

func statusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"service":"portal-backend","version":"1.0.0","status":"running"}`)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
