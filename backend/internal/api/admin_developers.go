package api

import (
	"database/sql"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/synchrodev/backend/internal/auth"
	"github.com/synchrodev/backend/internal/models"
)

var avatarColors = []string{
	"#10b981", "#3b82f6", "#8b5cf6", "#ec4899", "#f59e0b",
	"#06b6d4", "#ef4444", "#14b8a6", "#6366f1", "#84cc16",
}

func pickColor(seed string) string {
	sum := 0
	for _, c := range seed {
		sum += int(c)
	}
	return avatarColors[sum%len(avatarColors)]
}

type createDeveloperReq struct {
	Email    string `json:"email" binding:"required,email"`
	FullName string `json:"full_name" binding:"required"`
	Role     string `json:"role"` // optional, defaults to "developer"
}

type developerWithKey struct {
	User                  models.User `json:"user"`
	InitialAccessKey      string      `json:"initial_access_key,omitempty"`
	InitialAccessKeyLabel string      `json:"initial_access_key_label,omitempty"`
}

// POST /api/admin/developers — create a developer AND mint their first Access Key.
// The plaintext is shown to the admin once in the response — never again.
func (s *Server) handleCreateDeveloper(c *gin.Context) {
	var req createDeveloperReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	role := strings.ToLower(strings.TrimSpace(req.Role))
	if role == "" {
		role = "developer"
	}
	if role != "developer" && role != "admin" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "role must be 'developer' or 'admin'"})
		return
	}

	user := models.User{
		ID:        uuid.NewString(),
		Email:     email,
		FullName:  strings.TrimSpace(req.FullName),
		Role:      models.Role(role),
		IsActive:  true,
		Color:     pickColor(email),
		CreatedAt: time.Now().UTC(),
	}
	_, err := s.db.Exec(`
		INSERT INTO users (id, email, full_name, role, is_active, color, created_at)
		VALUES (?, ?, ?, ?, 1, ?, ?)`,
		user.ID, user.Email, user.FullName, string(user.Role), user.Color, user.CreatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			c.JSON(http.StatusConflict, gin.H{"error": "email already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Mint the first key right away — most admins want this.
	plain, prefix, hash, err := auth.GenerateAccessKey()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	keyID := uuid.NewString()
	_, err = s.db.Exec(`
		INSERT INTO access_keys (id, user_id, label, prefix, key_hash, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		keyID, user.ID, "initial", prefix, hash, time.Now().UTC())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, developerWithKey{
		User:                  user,
		InitialAccessKey:      plain,
		InitialAccessKeyLabel: "initial",
	})
}

func (s *Server) handleListDevelopers(c *gin.Context) {
	rows, err := s.db.Query(`
		SELECT id, email, full_name, role, is_active, color, created_at, last_seen_at
		FROM users ORDER BY created_at DESC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	out := make([]models.User, 0)
	for rows.Next() {
		var u models.User
		var role string
		var active int
		var lastSeen sql.NullTime
		if err := rows.Scan(&u.ID, &u.Email, &u.FullName, &role, &active, &u.Color, &u.CreatedAt, &lastSeen); err == nil {
			u.Role = models.Role(role)
			u.IsActive = active == 1
			if lastSeen.Valid {
				t := lastSeen.Time
				u.LastSeenAt = &t
			}
			out = append(out, u)
		}
	}
	c.JSON(http.StatusOK, out)
}

func (s *Server) handleDeactivateDeveloper(c *gin.Context) {
	id := c.Param("id")
	if id == auth.CurrentUserID(c) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot deactivate yourself"})
		return
	}
	// Deactivate the user AND revoke every active key.
	now := time.Now().UTC()
	tx, err := s.db.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE users SET is_active = 0 WHERE id = ?`, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if _, err := tx.Exec(`UPDATE access_keys SET revoked_at = ? WHERE user_id = ? AND revoked_at IS NULL`,
		now, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
