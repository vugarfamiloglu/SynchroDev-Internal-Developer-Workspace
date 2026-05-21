package api

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/synchrodev/backend/internal/auth"
	"github.com/synchrodev/backend/internal/models"
)

type createKeyReq struct {
	Label     string     `json:"label"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// POST /api/admin/developers/:id/keys — mint a new key for an existing user.
// Plaintext returned in the response is the *only* time it's visible.
func (s *Server) handleCreateAccessKey(c *gin.Context) {
	userID := c.Param("id")
	var u models.User
	var role string
	err := s.db.QueryRow(`SELECT id, email, role FROM users WHERE id = ? AND is_active = 1`, userID).
		Scan(&u.ID, &u.Email, &role)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "developer not found"})
		return
	}

	var req createKeyReq
	_ = c.ShouldBindJSON(&req)
	if req.Label == "" {
		req.Label = "new key"
	}

	plain, prefix, hash, err := auth.GenerateAccessKey()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	keyID := uuid.NewString()
	_, err = s.db.Exec(`
		INSERT INTO access_keys (id, user_id, label, prefix, key_hash, expires_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		keyID, userID, req.Label, prefix, hash, req.ExpiresAt, time.Now().UTC())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"id":           keyID,
		"user_id":      userID,
		"label":        req.Label,
		"prefix":       prefix,
		"access_key":   plain, // shown once
		"expires_at":   req.ExpiresAt,
	})
}

// GET /api/admin/keys — list every key with status, no plaintext.
func (s *Server) handleListAccessKeys(c *gin.Context) {
	rows, err := s.db.Query(`
		SELECT k.id, k.user_id, u.email, k.label, k.prefix,
		       k.expires_at, k.revoked_at, k.last_used_at, k.created_at
		FROM access_keys k JOIN users u ON u.id = k.user_id
		ORDER BY k.created_at DESC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	out := make([]models.AccessKey, 0)
	for rows.Next() {
		var k models.AccessKey
		var exp, rev, last sql.NullTime
		if err := rows.Scan(&k.ID, &k.UserID, &k.UserEmail, &k.Label, &k.Prefix,
			&exp, &rev, &last, &k.CreatedAt); err == nil {
			if exp.Valid { t := exp.Time; k.ExpiresAt = &t }
			if rev.Valid { t := rev.Time; k.RevokedAt = &t }
			if last.Valid { t := last.Time; k.LastUsedAt = &t }
			out = append(out, k)
		}
	}
	c.JSON(http.StatusOK, out)
}

// DELETE /api/admin/keys/:id — revoke (don't delete — keep audit trail).
func (s *Server) handleRevokeAccessKey(c *gin.Context) {
	id := c.Param("id")
	res, err := s.db.Exec(`UPDATE access_keys SET revoked_at = ? WHERE id = ? AND revoked_at IS NULL`,
		time.Now().UTC(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "key not found or already revoked"})
		return
	}
	c.Status(http.StatusNoContent)
}
