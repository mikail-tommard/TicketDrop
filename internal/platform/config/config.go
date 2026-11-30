package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBPassword           string
	DBUser               string
	DB                   string
	TicketDropBuyerToken string
}

func New() *Config {
	_ = godotenv.Load()

	return &Config{
		DBPassword:           getEnv("POSTGRES_PASSWORD", ""),
		DBUser:               getEnv("POSTGRES_USER", ""),
		DB:                   getEnv("POSTGRES_DB", ""),
		TicketDropBuyerToken: getEnv("TICKETDROP_BUYER_TOKEN", ""),
	}
}

func getEnv(key, defaultValue string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return defaultValue
}
