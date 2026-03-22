package http

import (
	"database/sql"
	"lawn-management-system/internal/http/handlers"
	"lawn-management-system/internal/http/middleware"
	"lawn-management-system/pkg/config"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

// NewRouter creates and configures the HTTP router
func NewRouter(db *sql.DB, cfg *config.Config) *mux.Router {
	router := mux.NewRouter()

	// Initialize handlers
	healthHandler := handlers.NewHealthHandler()

	// Apply global middleware
	router.Use(middleware.LoggingMiddleware)
	router.Use(middleware.RecoveryMiddleware)

	// Configure CORS
	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   []string{cfg.FrontendURL},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})
	router.Use(corsHandler.Handler)

	// API routes
	api := router.PathPrefix("/api/v1").Subrouter()

	// Health check
	api.HandleFunc("/health", healthHandler.HealthCheck).Methods("GET")

	// Future route groups will be added here
	// Example:
	// venues := api.PathPrefix("/venues").Subrouter()
	// venues.HandleFunc("", venueHandler.List).Methods("GET")
	// venues.HandleFunc("", venueHandler.Create).Methods("POST")
	// venues.HandleFunc("/{id}", venueHandler.Get).Methods("GET")
	// venues.HandleFunc("/{id}", venueHandler.Update).Methods("PUT")
	// venues.HandleFunc("/{id}", venueHandler.Delete).Methods("DELETE")

	return router
}
