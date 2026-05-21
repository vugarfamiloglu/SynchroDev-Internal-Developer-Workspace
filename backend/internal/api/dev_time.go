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

type startTimerReq struct {
	TaskID *string `json:"task_id,omitempty"` // nullable — open-ended workday clock
	Note   string  `json:"note"`
}

// POST /api/dev/time-entries/start — start the clock. If another timer is
// already running, it gets stopped first so we never have two parallel timers
// per user.
func (s *Server) handleStartTimer(c *gin.Context) {
	uid := auth.CurrentUserID(c)
	var req startTimerReq
	_ = c.ShouldBindJSON(&req)

	// Validate task ownership if a task is attached.
	if req.TaskID != nil && *req.TaskID != "" {
		var assignee sql.NullString
		err := s.db.QueryRow(`SELECT assignee_id FROM tasks WHERE id = ?`, *req.TaskID).Scan(&assignee)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}
		if !assignee.Valid || assignee.String != uid {
			c.JSON(http.StatusForbidden, gin.H{"error": "task isn't assigned to you"})
			return
		}
	} else {
		req.TaskID = nil
	}

	// Stop any running timer first.
	s.stopRunningTimersForUser(uid)

	te := models.TimeEntry{
		ID:        uuid.NewString(),
		UserID:    uid,
		TaskID:    req.TaskID,
		Note:      req.Note,
		StartedAt: time.Now().UTC(),
	}
	_, err := s.db.Exec(`
		INSERT INTO time_entries (id, user_id, task_id, note, started_at, duration_seconds)
		VALUES (?, ?, ?, ?, ?, 0)`,
		te.ID, te.UserID, nullableStr(te.TaskID), te.Note, te.StartedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, s.loadRunningTimerForUser(uid))
}

// POST /api/dev/time-entries/:id/stop — stop the clock.
func (s *Server) handleStopTimer(c *gin.Context) {
	uid := auth.CurrentUserID(c)
	id := c.Param("id")
	var userID string
	var started time.Time
	var endedAt sql.NullTime
	err := s.db.QueryRow(`SELECT user_id, started_at, ended_at FROM time_entries WHERE id = ?`, id).
		Scan(&userID, &started, &endedAt)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "time entry not found"})
		return
	}
	if userID != uid {
		c.JSON(http.StatusForbidden, gin.H{"error": "not your entry"})
		return
	}
	if endedAt.Valid {
		c.JSON(http.StatusOK, gin.H{"ok": true, "already_stopped": true})
		return
	}
	now := time.Now().UTC()
	duration := int(now.Sub(started).Seconds())
	_, err = s.db.Exec(`UPDATE time_entries SET ended_at = ?, duration_seconds = ? WHERE id = ?`,
		now, duration, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"id":               id,
		"ended_at":         now,
		"duration_seconds": duration,
	})
}

// GET /api/dev/time-entries?days=7
func (s *Server) handleListMyTimeEntries(c *gin.Context) {
	uid := auth.CurrentUserID(c)
	limit := limitArg(c, 50, 200)
	rows, err := s.db.Query(`
		SELECT te.id, te.user_id, te.task_id, t.title, te.note, te.started_at, te.ended_at, te.duration_seconds
		FROM time_entries te
		LEFT JOIN tasks t ON t.id = te.task_id
		WHERE te.user_id = ?
		ORDER BY te.started_at DESC LIMIT ?`, uid, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	out := []models.TimeEntry{}
	for rows.Next() {
		if te := scanTimeEntry(rows); te != nil {
			out = append(out, *te)
		}
	}
	c.JSON(http.StatusOK, out)
}

func (s *Server) stopRunningTimersForUser(userID string) {
	rows, err := s.db.Query(`SELECT id, started_at FROM time_entries WHERE user_id = ? AND ended_at IS NULL`, userID)
	if err != nil {
		return
	}
	type running struct {
		id string
		start time.Time
	}
	var open []running
	for rows.Next() {
		var r running
		if err := rows.Scan(&r.id, &r.start); err == nil {
			open = append(open, r)
		}
	}
	rows.Close()
	now := time.Now().UTC()
	for _, r := range open {
		_, _ = s.db.Exec(`UPDATE time_entries SET ended_at = ?, duration_seconds = ? WHERE id = ?`,
			now, int(now.Sub(r.start).Seconds()), r.id)
	}
}

// scanTimeEntry reads a row produced by the common SELECT above.
func scanTimeEntry(r scanner) *models.TimeEntry {
	var te models.TimeEntry
	var taskID, taskTitle sql.NullString
	var endedAt sql.NullTime
	err := r.Scan(&te.ID, &te.UserID, &taskID, &taskTitle, &te.Note,
		&te.StartedAt, &endedAt, &te.DurationSeconds)
	if err != nil {
		return nil
	}
	if taskID.Valid { v := taskID.String; te.TaskID = &v }
	te.TaskTitle = taskTitle.String
	if endedAt.Valid { v := endedAt.Time; te.EndedAt = &v }
	if !endedAt.Valid {
		te.DurationSeconds = int(time.Since(te.StartedAt).Seconds())
	}
	return &te
}
