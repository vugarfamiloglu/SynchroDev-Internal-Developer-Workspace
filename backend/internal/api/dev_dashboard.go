package api

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/synchrodev/backend/internal/auth"
	"github.com/synchrodev/backend/internal/models"
)

type devDashboard struct {
	Stats        devStats          `json:"stats"`
	TodayTasks   []models.Task     `json:"today_tasks"`
	UpcomingTasks []models.Task    `json:"upcoming_tasks"`
	RecentEntries []models.TimeEntry `json:"recent_entries"`
	RunningTimer *models.TimeEntry `json:"running_timer,omitempty"`
}

type devStats struct {
	OpenTasks       int     `json:"open_tasks"`
	OverdueTasks    int     `json:"overdue_tasks"`
	CompletedThisWeek int   `json:"completed_this_week"`
	HoursThisWeek   float64 `json:"hours_this_week"`
	HoursToday      float64 `json:"hours_today"`
}

// GET /api/dev/dashboard — everything the developer's daily homepage needs.
func (s *Server) handleDevDashboard(c *gin.Context) {
	uid := auth.CurrentUserID(c)
	now := time.Now().UTC()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	weekAgo := now.Add(-7 * 24 * time.Hour)
	tomorrow := startOfDay.Add(24 * time.Hour)
	weekAhead := startOfDay.Add(7 * 24 * time.Hour)

	d := devDashboard{}

	_ = s.db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE assignee_id = ? AND status != 'done'`, uid).
		Scan(&d.Stats.OpenTasks)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE assignee_id = ? AND status != 'done'
		AND due_date IS NOT NULL AND due_date < ?`, uid, now).
		Scan(&d.Stats.OverdueTasks)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE assignee_id = ? AND completed_at >= ?`,
		uid, weekAgo).Scan(&d.Stats.CompletedThisWeek)

	var weekSecs, daySecs sql.NullInt64
	_ = s.db.QueryRow(`SELECT COALESCE(SUM(duration_seconds),0) FROM time_entries WHERE user_id = ? AND started_at >= ?`,
		uid, weekAgo).Scan(&weekSecs)
	_ = s.db.QueryRow(`SELECT COALESCE(SUM(duration_seconds),0) FROM time_entries WHERE user_id = ? AND started_at >= ?`,
		uid, startOfDay).Scan(&daySecs)
	d.Stats.HoursThisWeek = roundOne(float64(weekSecs.Int64) / 3600.0)
	d.Stats.HoursToday    = roundOne(float64(daySecs.Int64) / 3600.0)

	// Today's tasks — assigned to me, status != done, due_date today (or no due, in progress).
	d.TodayTasks = s.tasksForUserWindow(uid, "today", startOfDay, tomorrow)
	// Upcoming — next 7 days.
	d.UpcomingTasks = s.tasksForUserWindow(uid, "upcoming", tomorrow, weekAhead)

	// Recent timer entries.
	rows, err := s.db.Query(`
		SELECT te.id, te.user_id, te.task_id, t.title, te.note, te.started_at, te.ended_at, te.duration_seconds
		FROM time_entries te
		LEFT JOIN tasks t ON t.id = te.task_id
		WHERE te.user_id = ? ORDER BY te.started_at DESC LIMIT 10`, uid)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			te := scanTimeEntry(rows)
			if te != nil {
				d.RecentEntries = append(d.RecentEntries, *te)
			}
		}
	}
	d.RunningTimer = s.loadRunningTimerForUser(uid)
	if d.RecentEntries == nil { d.RecentEntries = []models.TimeEntry{} }

	c.JSON(http.StatusOK, d)
}

// GET /api/dev/workspace — my projects with live GitHub data.
type workspaceProject struct {
	Project models.Project        `json:"project"`
	Branches  []workspaceBranchSet `json:"branches"`
	OpenPRs   int                   `json:"open_prs"`
}

type workspaceBranchSet struct {
	RepoFullName string             `json:"repo_full_name"`
	Branches     any                `json:"branches"` // []github.Branch
	OpenPRs      any                `json:"open_prs"` // []github.PullRequest
	RecentCommits any               `json:"recent_commits"` // []github.Commit
}

func (s *Server) handleDevWorkspace(c *gin.Context) {
	uid := auth.CurrentUserID(c)
	rows, err := s.db.Query(`
		SELECT p.id, p.name, p.description, p.status, p.color, p.start_date,
		       p.planned_end_date, p.actual_end_date, p.created_at, p.updated_at
		FROM projects p JOIN project_members pm ON pm.project_id = p.id
		WHERE pm.user_id = ? AND p.status IN ('planning','in_progress','on_hold')
		ORDER BY p.updated_at DESC`, uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	projects := []models.Project{}
	for rows.Next() {
		var p models.Project
		var status string
		var planned, actual sql.NullTime
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &status, &p.Color,
			&p.StartDate, &planned, &actual, &p.CreatedAt, &p.UpdatedAt); err == nil {
			p.Status = models.ProjectStatus(status)
			if planned.Valid { t := planned.Time; p.PlannedEndDate = &t }
			if actual.Valid  { t := actual.Time;  p.ActualEndDate = &t }
			projects = append(projects, p)
		}
	}
	rows.Close()

	out := make([]workspaceProject, 0, len(projects))
	for _, p := range projects {
		repos := s.projectRepos(p.ID)
		wp := workspaceProject{Project: p}
		for _, r := range repos {
			branches, _ := s.gh.ListBranches(r.FullName)
			prs, _      := s.gh.ListPullRequests(r.FullName, "open", 5)
			commits, _  := s.gh.ListCommits(r.FullName, "", 5)
			wp.OpenPRs += len(prs)
			wp.Branches = append(wp.Branches, workspaceBranchSet{
				RepoFullName:  r.FullName,
				Branches:      branches,
				OpenPRs:       prs,
				RecentCommits: commits,
			})
		}
		out = append(out, wp)
	}
	c.JSON(http.StatusOK, out)
}

// GET /api/dev/tasks — only the developer's own tasks.
func (s *Server) handleDevTasks(c *gin.Context) {
	uid := auth.CurrentUserID(c)
	rows, err := s.db.Query(`
		SELECT t.id, t.project_id, p.name, p.color, t.title, t.description, t.status, t.priority,
		       t.assignee_id, u.full_name, u.color, t.created_by_id, t.due_date,
		       t.estimate_hours, t.created_at, t.updated_at, t.completed_at
		FROM tasks t
		JOIN projects p ON p.id = t.project_id
		LEFT JOIN users u ON u.id = t.assignee_id
		WHERE t.assignee_id = ? ORDER BY t.updated_at DESC LIMIT 500`, uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	out := []models.Task{}
	for rows.Next() {
		if t := scanTaskRow(rows); t != nil {
			out = append(out, *t)
		}
	}
	c.JSON(http.StatusOK, out)
}

// PATCH /api/dev/tasks/:id/status — let developers move their own tasks on the kanban.
type devTaskStatusReq struct {
	Status models.TaskStatus `json:"status" binding:"required"`
}

func (s *Server) handleDevTaskStatus(c *gin.Context) {
	uid := auth.CurrentUserID(c)
	id := c.Param("id")
	var req devTaskStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// Verify ownership.
	var assignee sql.NullString
	err := s.db.QueryRow(`SELECT assignee_id FROM tasks WHERE id = ?`, id).Scan(&assignee)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}
	if !assignee.Valid || assignee.String != uid {
		c.JSON(http.StatusForbidden, gin.H{"error": "you can only update your own tasks"})
		return
	}
	var completed any
	if req.Status == models.TaskDone {
		completed = time.Now().UTC()
	}
	_, err = s.db.Exec(`UPDATE tasks SET status = ?, updated_at = ?, completed_at = ? WHERE id = ?`,
		string(req.Status), time.Now().UTC(), completed, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, s.loadTask(id))
}

// ---- helpers ----

func (s *Server) tasksForUserWindow(userID, _ string, from, to time.Time) []models.Task {
	rows, err := s.db.Query(`
		SELECT t.id, t.project_id, p.name, p.color, t.title, t.description, t.status, t.priority,
		       t.assignee_id, u.full_name, u.color, t.created_by_id, t.due_date,
		       t.estimate_hours, t.created_at, t.updated_at, t.completed_at
		FROM tasks t
		JOIN projects p ON p.id = t.project_id
		LEFT JOIN users u ON u.id = t.assignee_id
		WHERE t.assignee_id = ? AND t.status != 'done'
		      AND (t.due_date IS NULL OR (t.due_date >= ? AND t.due_date < ?))
		ORDER BY COALESCE(t.due_date, t.updated_at) ASC
		LIMIT 25`, userID, from, to)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := []models.Task{}
	for rows.Next() {
		if t := scanTaskRow(rows); t != nil {
			out = append(out, *t)
		}
	}
	return out
}

func roundOne(v float64) float64 { return float64(int(v*10)) / 10 }
