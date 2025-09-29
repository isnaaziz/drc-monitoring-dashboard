package main

import (
	"log"
	"net/http"

	"drc-monitoring/config"
	"drc-monitoring/handlers"

	"github.com/rs/cors"
)

func main() {

	cfg := config.Load()
	cfg.Validate()
	apiHandler := handlers.NewAPIHandler(cfg)

	corsConfig := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"*"},
	})

	mux := http.NewServeMux()
	mux.HandleFunc("/health", apiHandler.HealthHandler)
	mux.HandleFunc("/api/status", apiHandler.StatusHandler)
	mux.HandleFunc("/api/resync", apiHandler.ResyncHandler)

	handler := corsConfig.Handler(mux)
	addr := ":" + cfg.Port

	log.Printf("DRC Monitoring API starting on %s", addr)
	log.Printf("Primary DSN configured: %s", config.MaskDSN(cfg.PrimaryDSN))
	log.Printf("DRC DSN configured: %s", config.MaskDSN(cfg.DRCDSN))
	log.Printf("Resync command: %s", cfg.ResyncCmd)

	log.Fatal(http.ListenAndServe(addr, handler))
}
