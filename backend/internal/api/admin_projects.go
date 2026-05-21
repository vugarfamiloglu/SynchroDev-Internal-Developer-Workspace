package api

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/synchrodev/backend/internal/models"
)

type projectReq struct {
	Name           string                `json:"name" binding:"required"`
	Description    string                `json:"description"`
	Status         models.ProjectStatus  `json:"status"`
	Color          string                `json:"color"`
	StartDate      time.Time             `json:"start_date"`
	PlannedEndDate *time.Time            `json:"planned_end_date,omitempty"`
	MemberIDs      []string              `json:"member_ids"`
	Repositories   []string              `json:"repositories"` // "owner/name" full names
}

func (s *Server) handleListProjects(c *gin.Context) {
	rows, err := s.db.Query(`
		SELECT id, name, description, status, color, start_date, planned_end_date, actual_end_date,
		       created_at, updated_at
		FROM projects ORDER BY created_at DESC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	out := []models.Project{}
	for rows.Next() {
		var p models.Project
		var status string
		var plannedEnd, actualEnd sql.NullTime
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &status, &p.Color, &p.StartDate,
			&plannedEnd, &actualEnd, &p.CreatedAt, &p.UpdatedAt); err == nil {
			p.Status = models.ProjectStatus(status)
			if plannedEnd.Valid { t := plannedEnd.Time; p.PlannedEndDate = &t }
			if actualEnd.Valid { t := actualEnd.Time; p.ActualEndDate = &t }
			out = append(out, p)
		}
	}
	rows.Close()

	// Enrich: members, repos, task counts (after rows closed so we don't deadlock).
	for i := range out {
		out[i].Members = s.projectMembers(out[i].ID)
		out[i].Repositories = s.projectRepos(out[i].ID)
		out[i].TaskCounts = s.projectTaskCounts(out[i].ID)
	}
	c.JSON(http.StatusOK, out)
}

func (s *Server) handleGetProject(c *gin.Context) {
	p, err := s.loadProject(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	p.Members = s.projectMembers(p.ID)
	p.Repositories = s.projectRepos(p.ID)
	p.TaskCounts = s.projectTaskCounts(p.ID)
	c.JSON(http.StatusOK, p)
}

func (s *Server) handleCreateProject(c *gin.Context) {
	var req projectReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Status == "" {
		req.Status = models.ProjectInProgress
	}
	if req.Color == "" {
		req.Color = "#6366f1"
	}
	if req.StartDate.IsZero() {
		req.StartDate = time.Now().UTC()
	}

	p := models.Project{
		ID:             uuid.NewString(),
		Name:           req.Name,
		Description:    req.Description,
		Status:         req.Status,
		Color:          req.Color,
		StartDate:      req.StartDate.UTC(),
		PlannedEndDate: req.PlannedEndDate,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}
	_, err := s.db.Exec(`
		INSERT INTO projects (id, name, description, status, color, start_date, planned_end_date, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ID, p.Name, p.Description, string(p.Status), p.Color,
		p.StartDate, p.PlannedEndDate, p.CreatedAt, p.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	s.setProjectMembers(p.ID, req.MemberIDs)
	s.setProjectRepos(p.ID, req.Repositories)

	full, _ := s.loadProject(p.ID)
	full.Members = s.projectMembers(p.ID)
	full.Repositories = s.projectRepos(p.ID)
	c.JSON(http.StatusCreated, full)
}

func (s *Server) handleUpdateProject(c *gin.Context) {
	p, err := s.loadProject(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	var req projectReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Name != "" {
		p.Name = req.Name
	}
	p.Description = req.Description
	if req.Status != "" {
		p.Status = req.Status
		if req.Status == models.ProjectCompleted && p.ActualEndDate == nil {
			now := time.Now().UTC()
			p.ActualEndDate = &now
		} else if req.Status != models.ProjectCompleted {
			p.ActualEndDate = nil
		}
	}
	if req.Color != "" {
		p.Color = req.Color
	}
	if !req.StartDate.IsZero() {
		p.StartDate = req.StartDate.UTC()
	}
	p.PlannedEndDate = req.PlannedEndDate
	p.UpdatedAt = time.Now().UTC()

	_, err = s.db.Exec(`
		UPDATE projects SET name=?, description=?, status=?, color=?, start_date=?,
		       planned_end_date=?, actual_end_date=?, updated_at=? WHERE id=?`,
		p.Name, p.Description, string(p.Status), p.Color, p.StartDate,
		p.PlannedEndDate, p.ActualEndDate, p.UpdatedAt, p.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if req.MemberIDs != nil {
		s.setProjectMembers(p.ID, req.MemberIDs)
	}
	if req.Repositories != nil {
		s.setProjectRepos(p.ID, req.Repositories)
	}

	p.Members = s.projectMembers(p.ID)
	p.Repositories = s.projectRepos(p.ID)
	p.TaskCounts = s.projectTaskCounts(p.ID)
	c.JSON(http.StatusOK, p)
}

func (s *Server) handleDeleteProject(c *gin.Context) {
	res, err := s.db.Exec(`DELETE FROM projects WHERE id = ?`, c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	c.Status(http.StatusNoContent)
}

// ---- helpers ----

func (s *Server) loadProject(id string) (*models.Project, error) {
	var p models.Project
	var status string
	var plannedEnd, actualEnd sql.NullTime
	err := s.db.QueryRow(`
		SELECT id, name, description, status, color, start_date, planned_end_date, actual_end_date,
		       created_at, updated_at
		FROM projects WHERE id = ?`, id).Scan(
		&p.ID, &p.Name, &p.Description, &status, &p.Color, &p.StartDate,
		&plannedEnd, &actualEnd, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	p.Status = models.ProjectStatus(status)
	if plannedEnd.Valid { t := plannedEnd.Time; p.PlannedEndDate = &t }
	if actualEnd.Valid  { t := actualEnd.Time;  p.ActualEndDate = &t }
	return &p, nil
}

func (s *Server) projectMembers(projectID string) []models.User {
	rows, err := s.db.Query(`
		SELECT u.id, u.email, u.full_name, u.role, u.is_active, u.color, u.created_at, u.last_seen_at
		FROM project_members pm JOIN users u ON u.id = pm.user_id
		WHERE pm.project_id = ?`, projectID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := []models.User{}
	for rows.Next() {
		var u models.User
		var role string
		var active int
		var lastSeen sql.NullTime
		if err := rows.Scan(&u.ID, &u.Email, &u.FullName, &role, &active, &u.Color, &u.CreatedAt, &lastSeen); err == nil {
			u.Role = models.Role(role)
			u.IsActive = active == 1
			if lastSeen.Valid { t := lastSeen.Time; u.LastSeenAt = &t }
			out = append(out, u)
		}
	}
	return out
}

func (s *Server) projectRepos(projectID string) []models.Repository {
	rows, err := s.db.Query(`
		SELECT id, project_id, full_name, default_branch, url, created_at
		FROM repositories WHERE project_id = ?`, projectID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := []models.Repository{}
	for rows.Next() {
		var r models.Repository
		if err := rows.Scan(&r.ID, &r.ProjectID, &r.FullName, &r.DefaultBranch, &r.URL, &r.CreatedAt); err == nil {
			out = append(out, r)
		}
	}
	return out
}

func (s *Server) projectTaskCounts(projectID string) *models.TaskCounts {
	tc := &models.TaskCounts{}
	rows, err := s.db.Query(`
		SELECT status, COUNT(*) FROM tasks WHERE project_id = ? GROUP BY status`, projectID)
	if err != nil {
		return tc
	}
	defer rows.Close()
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err == nil {
			tc.Total += count
			switch models.TaskStatus(status) {
			case models.TaskTodo: tc.Todo = count
			case models.TaskInProgress: tc.InProgress = count
			case models.TaskReview: tc.Review = count
			case models.TaskDone: tc.Done = count
			}
		}
	}
	return tc
}

func (s *Server) setProjectMembers(projectID string, memberIDs []string) {
	_, _ = s.db.Exec(`DELETE FROM project_members WHERE project_id = ?`, projectID)
	seen := map[string]bool{}
	for _, id := range memberIDs {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		_, _ = s.db.Exec(`INSERT INTO project_members (project_id, user_id) VALUES (?, ?)`,
			projectID, id)
	}
}

func (s *Server) setProjectRepos(projectID string, repoNames []string) {
	_, _ = s.db.Exec(`DELETE FROM repositories WHERE project_id = ?`, projectID)
	seen := map[string]bool{}
	for _, full := range repoNames {
		full = strings.TrimSpace(full)
		if full == "" || seen[full] {
			continue
		}
		seen[full] = true
		// We don't fetch live repo metadata here — the GitHub layer does that lazily.
		repo, _ := s.gh.GetRepo(full)
		defBranch := "main"
		url := "https://github.com/" + full
		if repo != nil {
			defBranch = repo.DefaultBranch
			url = repo.URL
		}
		_, _ = s.db.Exec(`
			INSERT INTO repositories (id, project_id, full_name, default_branch, url)
			VALUES (?, ?, ?, ?, ?)`,
			uuid.NewString(), projectID, full, defBranch, url)
	}
}
