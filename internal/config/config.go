package config

import "os"

type Config struct {
	Port           string
	DBPath         string
	SessionMinutes int
}

func Load() Config {
	return Config{
		Port:           getEnv("PORT", "8080"),
		DBPath:         getEnv("DB_PATH", "./data/forum.db"),
		SessionMinutes: 60, // default session lifetime; adjust as needed
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
