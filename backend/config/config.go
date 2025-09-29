package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	PrimaryDSN string
	DRCDSN     string
	AdminToken string
	ResyncCmd  string
	Port       string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Printf("No .env file found or error loading it: %v", err)
	}

	config := &Config{
		PrimaryDSN: os.Getenv("PRIMARY_DSN"),
		DRCDSN:     os.Getenv("DRC_DSN"),
		AdminToken: os.Getenv("ADMIN_TOKEN"),
		ResyncCmd:  os.Getenv("RESYNC_CMD"),
		Port:       os.Getenv("PORT"),
	}

	if config.Port == "" {
		config.Port = "8080"
	}

	return config
}

// Validate checks if the configuration is valid and logs warnings
func (c *Config) Validate() {
	if c.PrimaryDSN == "" && c.DRCDSN == "" {
		log.Println("WARNING: No database DSN configured - monitoring will be limited")
	}

	if c.PrimaryDSN == "" {
		log.Println("WARNING: PRIMARY_DSN not set - primary database monitoring disabled")
	}

	if c.DRCDSN == "" {
		log.Println("WARNING: DRC_DSN not set - DRC database monitoring disabled")
	}

	if c.AdminToken == "" {
		log.Println("WARNING: ADMIN_TOKEN not set - resync endpoint will be disabled")
	}
}

func MaskDSN(dsn string) string {
	if dsn == "" {
		return "not configured"
	}

	if len(dsn) > 20 {
		return dsn[:10] + "..." + dsn[len(dsn)-10:]
	}
	return "***"
}
