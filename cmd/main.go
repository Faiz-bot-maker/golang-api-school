package main

import (
	"golang-school/internal/config"

	"github.com/gorilla/mux"
)

func main() {
	// Load config dari .env
	viperConfig := config.NewViper()

	// Setup logger
	log := config.NewLogger(viperConfig)

	// Koneksi database
	db := config.NewDatabase(viperConfig, log)

	// Setup validator
	validate := config.NewValidator()

	// Router
	router := mux.NewRouter()

	// Server
	app := config.NewServer(viperConfig, router)

	// Bootstrap dependency injection
	config.Bootstrap(&config.BootstrapConfig{
		DB:       db,
		Router:   router,
		Log:      log,
		Validate: validate,
		Config:   viperConfig,
	})

	log.Info("Server sedang berjalan")

	if err := app.ListenAndServe(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
