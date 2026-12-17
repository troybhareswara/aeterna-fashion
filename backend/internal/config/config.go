package config

import (
	"os"
	"strings"
)

type Config struct {
	ListenAddr    string
	DBPath        string
	MediaDir      string
	ProofDir      string
	StaticDir     string
	CookieSecure  bool
	AllowedOrigin string
	AdminEmail    string
	AdminPassword string
}

func Load() Config {
	return Config{
		ListenAddr:    envOrDefault("AETERNA_ADDR", "127.0.0.1:8080"),
		DBPath:        envOrDefault("AETERNA_DB_PATH", "./data/aeterna.db"),
		MediaDir:      envOrDefault("AETERNA_MEDIA_DIR", "./uploads/media"),
		ProofDir:      envOrDefault("AETERNA_PROOF_DIR", "./data/proofs"),
		StaticDir:     strings.TrimSpace(os.Getenv("AETERNA_STATIC_DIR")),
		CookieSecure:  strings.EqualFold(os.Getenv("AETERNA_COOKIE_SECURE"), "true"),
		AllowedOrigin: strings.TrimSpace(os.Getenv("AETERNA_ALLOWED_ORIGIN")),
		AdminEmail:    strings.TrimSpace(os.Getenv("AETERNA_ADMIN_EMAIL")),
		AdminPassword: os.Getenv("AETERNA_ADMIN_PASSWORD"),
	}
}

func envOrDefault(key, fallback string) string {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback
	}
	return val
}
