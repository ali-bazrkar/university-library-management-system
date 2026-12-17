package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port      string
	DBPath    string
	AppSecret string
	Seed      bool
	NoBrowser bool
	DevCORS   bool
}

func Load() Config {
	return Config{
		Port:      getenv("PORT", "8080"),
		DBPath:    getenv("DB_PATH", "./library.db"),
		AppSecret: getenv("APP_SECRET", "dev-secret-change-me"),
		Seed:      getenvBool("SEED", true),
		NoBrowser: getenvBool("NO_BROWSER", false),
		DevCORS:   getenvBool("DEV_CORS", false),
	}
}

func getenv(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func getenvBool(key string, def bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}
