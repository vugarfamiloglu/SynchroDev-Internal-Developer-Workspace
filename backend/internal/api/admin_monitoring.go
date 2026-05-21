package api

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/synchrodev/backend/internal/github"
	"github.com/synchrodev/backend/internal/models"
)

type workspaceCard struct {
	User           models.User           `json:"user"`
	ActiveTasks    int                   `json:"active_tasks"`
	OverdueTasks   int                   `json:"overdue_tasks"`
	HoursThisWeek  float64               `json:"hours_this_week"`
	CurrentTimer   *models.TimeEntry     `json:"current_timer,omitempty"`
	GitHubActivity *github.UserActivity  `json:"github_activity,omitempty"`
}

// GET /api/admin/monitoring/workspaces — one card per developer
// with their workload, latest GitHub activity, and any running timer.
func (s *Server) handleMonitoringWorkspaces(c *gin.Context) {
	rows, err := s.db.Query(`
		SELECT id, email, full_name, role, is_active, color, created_at, last_seen_at
		FROM users WHERE role = 'developer' AND is_active = 1
		ORDER BY full_name ASC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	devs := []models.User{}
	for rows.Next() {
		var u models.User
		var role string
		var active int
		var lastSeen sql.NullTime
		if err := rows.Scan(&u.ID, &u.Email, &u.FullName, &role, &active, &u.Color, &u.CreatedAt, &lastSeen); err == nil {
			u.Role = models.Role(role)
			u.IsActive = active == 1
			if lastSeen.Valid { t := lastSeen.Time; u.LastSeenAt = &t }
			devs = append(devs, u)
		}
	}
	rows.Close()

	weekAgo := time.Now().UTC().Add(-7 * 24 * time.Hour)
	out := make([]workspaceCard, 0, len(devs))
	for _, u := range devs {
		card := workspaceCard{User: u}

		_ = s.db.QueryRow(`
			SELECT COUNT(*) FROM tasks WHERE assignee_id = ? AND status IN ('in_progress','review')`, u.ID).
			Scan(&card.ActiveTasks)
		_ = s.db.QueryRow(`
			SELECT COUNT(*) FROM tasks WHERE assignee_id = ? AND status != 'done'
			AND due_date IS NOT NULL AND due_date < CURRENT_TIMESTAMP`, u.ID).
			Scan(&card.OverdueTasks)

		var totalSecs sql.NullInt64
		_ = s.db.QueryRow(`
			SELECT COALESCE(SUM(duration_seconds), 0) FROM time_entries
			WHERE user_id = ? AND started_at >= ?`, u.ID, weekAgo).
			Scan(&totalSecs)
		card.HoursThisWeek = float64(totalSecs.Int64) / 3600.0
		card.HoursThisWeek = float64(int(card.HoursThisWeek*10)) / 10

		// Running timer (ended_at IS NULL).
		card.CurrentTimer = s.loadRunningTimerForUser(u.ID)

		// GitHub activity (mock).
		if act, err := s.gh.ActivityForUser(githubUsernameFor(u), 7); err == nil {
			card.GitHubActivity = act
		}

		out = append(out, card)
	}
	c.JSON(http.StatusOK, out)
}

// GET /api/admin/analytics/gantt — one row per project, with normalised dates.
func (s *Server) handleGanttData(c *gin.Context) {
	rows, err := s.db.Query(`
		SELECT id, name, color, status, start_date, planned_end_date, actual_end_date
		FROM projects
		WHERE status != 'cancelled'
		ORDER BY start_date ASC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	type ganttRow struct {
		ID         string    `json:"id"`
		Name       string    `json:"name"`
		Color      string    `json:"color"`
		Status     string    `json:"status"`
		Start      time.Time `json:"start"`
		End        time.Time `json:"end"`
		IsForecast bool      `json:"is_forecast"`
		ProgressPct float64  `json:"progress_pct"`
	}
	out := []ganttRow{}
	for rows.Next() {
		var g ganttRow
		var planned, actual sql.NullTime
		if err := rows.Scan(&g.ID, &g.Name, &g.Color, &g.Status, &g.Start, &planned, &actual); err != nil {
			continue
		}
		if actual.Valid {
			g.End = actual.Time
			g.IsForecast = false
		} else if planned.Valid {
			g.End = planned.Time
			g.IsForecast = true
		} else {
			g.End = time.Now().UTC().Add(30 * 24 * time.Hour) // arbitrary placeholder
			g.IsForecast = true
		}
		// Progress: portion of the project's calendar that has elapsed (capped
		// at 100). If the project is marked completed, it's 100.
		now := time.Now().UTC()
		if g.Status == "completed" {
			g.ProgressPct = 100
		} else if !g.End.After(g.Start) {
			g.ProgressPct = 100
		} else {
			elapsed := now.Sub(g.Start).Hours()
			total := g.End.Sub(g.Start).Hours()
			g.ProgressPct = elapsed / total * 100
			if g.ProgressPct < 0 { g.ProgressPct = 0 }
			if g.ProgressPct > 100 { g.ProgressPct = 100 }
			g.ProgressPct = float64(int(g.ProgressPct*10)) / 10
		}
		out = append(out, g)
	}
	c.JSON(http.StatusOK, out)
}

// GET /api/admin/analytics/performance?days=7 — per-developer metrics.
func (s *Server) handlePerformanceAnalytics(c *gin.Context) {
	days := 7
	if v := c.Query("days"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 90 {
			days = n
		}
	}
	since := time.Now().UTC().Add(-time.Duration(days) * 24 * time.Hour)

	type perfRow struct {
		User           models.User `json:"user"`
		HoursLogged    float64     `json:"hours_logged"`
		TasksCompleted int         `json:"tasks_completed"`
		Commits        int         `json:"commits"`
		PRsMerged      int         `json:"prs_merged"`
	}
	rows, err := s.db.Query(`
		SELECT id, email, full_name, role, is_active, color, created_at, last_seen_at
		FROM users WHERE role = 'developer' AND is_active = 1
		ORDER BY full_name ASC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	devs := []models.User{}
	for rows.Next() {
		var u models.User
		var role string
		var active int
		var lastSeen sql.NullTime
		if err := rows.Scan(&u.ID, &u.Email, &u.FullName, &role, &active, &u.Color, &u.CreatedAt, &lastSeen); err == nil {
			u.Role = models.Role(role)
			u.IsActive = active == 1
			if lastSeen.Valid { t := lastSeen.Time; u.LastSeenAt = &t }
			devs = append(devs, u)
		}
	}
	rows.Close()

	out := make([]perfRow, 0, len(devs))
	for _, u := range devs {
		row := perfRow{User: u}
		var totalSecs sql.NullInt64
		_ = s.db.QueryRow(`SELECT COALESCE(SUM(duration_seconds),0) FROM time_entries WHERE user_id = ? AND started_at >= ?`,
			u.ID, since).Scan(&totalSecs)
		row.HoursLogged = float64(totalSecs.Int64) / 3600.0
		row.HoursLogged = float64(int(row.HoursLogged*10)) / 10

		_ = s.db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE assignee_id = ? AND completed_at IS NOT NULL AND completed_at >= ?`,
			u.ID, since).Scan(&row.TasksCompleted)

		if act, err := s.gh.ActivityForUser(githubUsernameFor(u), days); err == nil && act != nil {
			row.Commits = act.Commits
			row.PRsMerged = act.PRsMerged
		}
		out = append(out, row)
	}
	c.JSON(http.StatusOK, out)
}

// loadRunningTimerForUser is shared with the developer endpoints.
func (s *Server) loadRunningTimerForUser(userID string) *models.TimeEntry {
	var te models.TimeEntry
	var taskID sql.NullString
	var taskTitle sql.NullString
	err := s.db.QueryRow(`
		SELECT te.id, te.user_id, te.task_id, t.title, te.note, te.started_at
		FROM time_entries te
		LEFT JOIN tasks t ON t.id = te.task_id
		WHERE te.user_id = ? AND te.ended_at IS NULL
		ORDER BY te.started_at DESC LIMIT 1`, userID).
		Scan(&te.ID, &te.UserID, &taskID, &taskTitle, &te.Note, &te.StartedAt)
	if err != nil {
		return nil
	}
	if taskID.Valid { v := taskID.String; te.TaskID = &v }
	te.TaskTitle = taskTitle.String
	te.DurationSeconds = int(time.Since(te.StartedAt).Seconds())
	return &te
}

// In a real GitHub integration the mapping would come from a per-user GitHub
// login stored on the User row. The mock seeds based on email local-part.
func githubUsernameFor(u models.User) string {
	at := indexByte(u.Email, '@')
	if at <= 0 {
		return u.FullName
	}
	return u.Email[:at]
}

func indexByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}
