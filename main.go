package main

import (
	"log"
	"net/http"
	"os"
	"strconv"

	"cyanothece/internal/config"
	"cyanothece/internal/handlers"
	"cyanothece/internal/middleware"

	"github.com/gorilla/mux"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Create router
	router := mux.NewRouter()

	// Add middleware
	router.Use(middleware.CORS)
	router.Use(middleware.Logging)
	router.Use(middleware.MaxSizeMiddleware(cfg.MaxUploadSize))

	// Initialize handler
	handler := handlers.NewImageHandler(cfg)

	// Routes
	router.HandleFunc("/convert", handler.ConvertImage).Methods("POST")
	router.HandleFunc("/health", handler.Health).Methods("GET")
	router.HandleFunc("/", handler.Info).Methods("GET")

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = strconv.Itoa(cfg.Port)
	}

	log.Printf("🚀 WebP Conversion Service starting on port %s", port)
	log.Printf("📊 Max upload size: %d MB", cfg.MaxUploadSize/(1024*1024))
	
	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}