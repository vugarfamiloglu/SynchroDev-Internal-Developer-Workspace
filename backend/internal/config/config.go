package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	DatabasePath   string
	JWTSecret      string
	JWTTTL         time.Duration
	AllowedOrigins []string

	BootstrapAdminEmail string
	BootstrapAdminName  string

	GitHubMode               string // "mock" | "real"
	GitHubAppID              string
	GitHubAppPrivateKeyPath  string
	GitHubInstallationID     string
}

func Load() *Config {
	_ = godotenv.Load()
	cfg := &Config{
		Port:                    env("PORT", "6060"),
		DatabasePath:            env("DATABASE_PATH", "./synchrodev.db"),
		JWTSecret:               env("JWT_SECRET", "dev-only-secret-please-change-now-32chars-plus"),
		JWTTTL:                  time.Duration(envInt("JWT_TTL_HOURS", 168)) * time.Hour,
		AllowedOrigins:          csv(env("ALLOWED_ORIGINS", "http://localhost:3000")),
		BootstrapAdminEmail:     env("BOOTSTRAP_ADMIN_EMAIL", "admin@synchrodev.local"),
		BootstrapAdminName:      env("BOOTSTRAP_ADMIN_NAME", "Team Lead"),
		GitHubMode:              env("GITHUB_MODE", "mock"),
		GitHubAppID:             env("GITHUB_APP_ID", ""),
		GitHubAppPrivateKeyPath: env("GITHUB_APP_PRIVATE_KEY_PATH", ""),
		GitHubInstallationID:    env("GITHUB_INSTALLATION_ID", ""),
	}
	if cfg.JWTSecret == "dev-only-secret-please-change-now-32chars-plus" {
		log.Println("[warn] using default JWT secret — set JWT_SECRET in .env for production")
	}
	return cfg
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
func envInt(k string, def int) int {
	if v := os.Getenv(k); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
func csv(s string) []string {
	out := []string{}
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
