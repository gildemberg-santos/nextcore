// Package config reads and validates the API environment.
package config

import (
	"errors"
	"strings"
)

type Config struct {
	Env      string
	Port     string
	MongoURI string
	MongoDB  string

	// AllowedOrigin is an extra site origin accepted by the CSRF check, needed
	// when the static site proxies /api to this API on another host.
	AllowedOrigin string

	CookieName   string
	CookieSecure bool

	BootstrapName     string
	BootstrapEmail    string
	BootstrapPassword string
}

func Load(getenv func(string) string) (Config, error) {
	value := func(key, fallback string) string {
		if v := strings.TrimSpace(getenv(key)); v != "" {
			return v
		}
		return fallback
	}
	cfg := Config{
		Env:               value("APP_ENV", "development"),
		Port:              value("PORT", "8080"),
		MongoURI:          value("MONGO_URI", value("MONGODB_URI", "mongodb://127.0.0.1:27017")),
		MongoDB:           value("MONGO_DB", "nextcore_dev"),
		AllowedOrigin:     strings.TrimRight(value("ADMIN_ALLOWED_ORIGIN", ""), "/"),
		BootstrapName:     value("ADMIN_BOOTSTRAP_NAME", ""),
		BootstrapEmail:    value("ADMIN_BOOTSTRAP_EMAIL", ""),
		BootstrapPassword: getenv("ADMIN_BOOTSTRAP_PASSWORD"),
	}
	cfg.CookieSecure = cfg.Env == "production"
	cfg.CookieName = "nextcore_admin"
	if cfg.CookieSecure {
		// The __Host- prefix requires Secure, Path=/ and no Domain.
		cfg.CookieName = "__Host-nextcore_admin"
	}
	if !strings.HasPrefix(cfg.MongoURI, "mongodb://") && !strings.HasPrefix(cfg.MongoURI, "mongodb+srv://") {
		return Config{}, errors.New("MONGO_URI must start with mongodb:// or mongodb+srv://")
	}
	return cfg, nil
}

// HasBootstrap reports whether the first owner can be created from the environment.
func (c Config) HasBootstrap() bool {
	return c.BootstrapName != "" && c.BootstrapEmail != "" && c.BootstrapPassword != ""
}
