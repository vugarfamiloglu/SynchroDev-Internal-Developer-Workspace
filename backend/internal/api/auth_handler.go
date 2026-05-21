package api

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/synchrodev/backend/internal/auth"
	"github.com/synchrodev/backend/internal/models"
)

type keyExchangeReq struct {
	AccessKey string `json:"access_key" binding:"required"`
}

type authResp struct {
	Token     string      `json:"token"`
	ExpiresAt time.Time   `json:"expires_at"`
	User      models.User `json:"user"`
}

// handleKeyExchange — the only way into the system. Trade a (one-time-shown,
// long-lived) Access Key for a (short-lived) JWT. The JWT carries the role
// claim used by RBAC middleware everywhere else.
func (s *Server) handleKeyExchange(c *gin.Context) {
	var req keyExchangeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	plaintext := strings.TrimSpace(req.AccessKey)
	if plaintext == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "access key required"})
		return
	}

	// Look up any non-revoked, non-expired key whose prefix matches. Then
	// bcrypt-verify the plaintext against the stored hash. We scan by prefix
	// because bcrypt is slow — we want at most a handful of candidates.
	prefix := plaintext
	if len(prefix) > 10 {
		prefix = prefix[:10]
	}
	rows, err := s.db.Query(`
		SELECT k.id, k.user_id, k.key_hash, k.expires_at, k.revoked_at, u.role, u.is_active
		FROM access_keys k JOIN users u ON u.id = k.user_id
		WHERE k.prefix = ? AND k.revoked_at IS NULL
		      AND (k.expires_at IS NULL OR k.expires_at > CURRENT_TIMESTAMP)
		      AND u.is_active = 1`, prefix)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Drain rows into memory BEFORE closing, then close BEFORE the next DB call.
	// SQLite is configured with SetMaxOpenConns(1), so holding `rows` open while
	// running another query on the same handle would deadlock.
	type candidate struct{ id, userID, hash string }
	var candidates []candidate
	for rows.Next() {
		var (
			keyID, userID, hash string
			expiresAt, revokedAt sql.NullTime
			role string
			active int
		)
		if err := rows.Scan(&keyID, &userID, &hash, &expiresAt, &revokedAt, &role, &active); err != nil {
			continue
		}
		candidates = append(candidates, candidate{keyID, userID, hash})
	}
	rows.Close()

	var matchedKey, matchedUser string
	for _, cand := range candidates {
		if auth.VerifyAccessKey(plaintext, cand.hash) {
			matchedKey = cand.id
			matchedUser = cand.userID
			break
		}
	}

	if matchedKey == "" {
		// Constant-ish response regardless of why — don't leak whether prefix matched.
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired access key"})
		return
	}

	// Load full user record.
	var user models.User
	var role string
	var active int
	var lastSeen sql.NullTime
	err = s.db.QueryRow(`
		SELECT id, email, full_name, role, is_active, color, created_at, last_seen_at
		FROM users WHERE id = ?`, matchedUser).Scan(
		&user.ID, &user.Email, &user.FullName, &role, &active, &user.Color, &user.CreatedAt, &lastSeen)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	user.Role = models.Role(role)
	user.IsActive = active == 1
	if lastSeen.Valid {
		t := lastSeen.Time
		user.LastSeenAt = &t
	}

	// Bump last_used_at + last_seen_at.
	now := time.Now().UTC()
	_, _ = s.db.Exec(`UPDATE access_keys SET last_used_at = ? WHERE id = ?`, now, matchedKey)
	_, _ = s.db.Exec(`UPDATE users SET last_seen_at = ? WHERE id = ?`, now, user.ID)

	token, exp, err := s.jwt.Issue(user.ID, user.Email, user.FullName, string(user.Role))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, authResp{Token: token, ExpiresAt: exp, User: user})
}

func (s *Server) handleMe(c *gin.Context) {
	var user models.User
	var role string
	var active int
	var lastSeen sql.NullTime
	err := s.db.QueryRow(`
		SELECT id, email, full_name, role, is_active, color, created_at, last_seen_at
		FROM users WHERE id = ?`, auth.CurrentUserID(c)).Scan(
		&user.ID, &user.Email, &user.FullName, &role, &active, &user.Color, &user.CreatedAt, &lastSeen)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	user.Role = models.Role(role)
	user.IsActive = active == 1
	if lastSeen.Valid {
		t := lastSeen.Time
		user.LastSeenAt = &t
	}
	c.JSON(http.StatusOK, user)
}
