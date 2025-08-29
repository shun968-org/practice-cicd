package config

import (
	"os"
)

type Environment struct {
	Name        string
	LogLevel    string
	Debug       bool
	DatabaseURL string
	APIKey      string
}

func GetEnvironment() Environment {
	envName := os.Getenv("ENVIRONMENT_NAME")

	switch envName {
	case "production":
		return Environment{
			Name:        "production",
			LogLevel:    "warn",
			Debug:       false,
			DatabaseURL: os.Getenv("DATABASE_URL"),
			APIKey:      os.Getenv("API_KEY"),
		}
	case "staging":
		return Environment{
			Name:        "staging",
			LogLevel:    "info",
			Debug:       false,
			DatabaseURL: os.Getenv("DATABASE_URL"),
			APIKey:      os.Getenv("API_KEY"),
		}
	default: // development
		return Environment{
			Name:        "development",
			LogLevel:    "debug",
			Debug:       true,
			DatabaseURL: os.Getenv("DATABASE_URL"),
			APIKey:      os.Getenv("API_KEY"),
		}
	}
}
