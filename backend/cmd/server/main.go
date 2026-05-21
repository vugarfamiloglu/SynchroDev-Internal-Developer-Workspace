package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/synchrodev/backend/internal/api"
	"github.com/synchrodev/backend/internal/auth"
	"github.com/synchrodev/backend/internal/config"
	"github.com/synchrodev/backend/internal/db"
	"github.com/synchrodev/backend/internal/github"
)

func main() {
	cfg := config.Load()

	database, err := db.Open(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer database.Close()

	jwt := auth.NewJWT(cfg.JWTSecret, cfg.JWTTTL)

	// Pick GitHub implementation.
	var gh github.Client
	if cfg.GitHubMode == "real" {
		gh = github.NewReal(cfg.GitHubAppID, cfg.GitHubAppPrivateKeyPath, cfg.GitHubInstallationID)
		log.Println("[github] mode=real (requires GITHUB_APP_* env vars)")
	} else {
		gh = github.NewMock()
		log.Println("[github] mode=mock (deterministic seeded data)")
	}

	// Bootstrap admin if none exists. Prints the key once — admins copy it
	// from logs the first time they boot the server.
	if err := bootstrapAdminIfNeeded(database, cfg); err != nil {
		log.Fatalf("bootstrap admin: %v", err)
	}

	srv := api.NewServer(cfg, database, jwt, gh)
	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           srv.Router(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
	}

	go func() {
		log.Printf("[server] SynchroDev listening on :%s", cfg.Port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	log.Println("[server] shutdown...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
	log.Println("[server] bye")
}

// bootstrapAdminIfNeeded creates a single admin user + one Access Key on the
// very first boot. Both are derived from BOOTSTRAP_ADMIN_* env vars; the key
// is generated fresh and printed to stdout EXACTLY once.
func bootstrapAdminIfNeeded(database *sql.DB, cfg *config.Config) error {
	var count int
	if err := database.QueryRow(`SELECT COUNT(*) FROM users WHERE role = 'admin'`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	uid := uuid.NewString()
	email := strings.ToLower(strings.TrimSpace(cfg.BootstrapAdminEmail))
	if email == "" {
		email = "admin@synchrodev.local"
	}
	name := cfg.BootstrapAdminName
	if name == "" {
		name = "Team Lead"
	}
	_, err := database.Exec(`
		INSERT INTO users (id, email, full_name, role, is_active, color, created_at)
		VALUES (?, ?, ?, 'admin', 1, '#10b981', ?)`,
		uid, email, name, time.Now().UTC())
	if err != nil {
		return err
	}

	plain, prefix, hash, err := auth.GenerateAccessKey()
	if err != nil {
		return err
	}
	keyID := uuid.NewString()
	_, err = database.Exec(`
		INSERT INTO access_keys (id, user_id, label, prefix, key_hash, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		keyID, uid, "bootstrap", prefix, hash, time.Now().UTC())
	if err != nil {
		return err
	}

	log.Println("======================================================================")
	log.Println("[bootstrap] No admin found. Created one — sign in with this key:")
	log.Printf("[bootstrap] Email:      %s", email)
	log.Printf("[bootstrap] Access key: %s", plain)
	log.Println("[bootstrap] This is the ONLY time the plaintext is shown. Save it now.")
	log.Println("======================================================================")
	return nil
}
