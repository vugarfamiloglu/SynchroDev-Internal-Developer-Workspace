package api

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/synchrodev/backend/internal/auth"
	"github.com/synchrodev/backend/internal/models"
)

type taskReq struct {
	ProjectID     string              `json:"project_id" binding:"required"`
	Title         string              `json:"title" binding:"required"`
	Description   string              `json:"description"`
	Status        models.TaskStatus   `json:"status"`
	Priority      models.TaskPriority `json:"priority"`
	AssigneeID    *string             `json:"assignee_id,omitempty"`
	DueDate       *time.Time          `json:"due_date,omitempty"`
	EstimateHours *float64            `json:"estimate_hours,omitempty"`
}

// GET /api/admin/tasks?project=&assignee=&status=
func (s *Server) handleListTasks(c *gin.Context) {
	q := `SELECT t.id, t.project_id, p.name, p.color, t.title, t.description, t.status, t.priority,
	             t.assignee_id, u.full_name, u.color, t.created_by_id, t.due_date,
	             t.estimate_hours, t.created_at, t.updated_at, t.completed_at
	      FROM tasks t
	      JOIN projects p ON p.id = t.project_id
	      LEFT JOIN users u ON u.id = t.assignee_id
	      WHERE 1=1`
	args := []any{}
	if pid := c.Query("project"); pid != "" {
		q += " AND t.project_id = ?"
		args = append(args, pid)
	}
	if aid := c.Query("assignee"); aid != "" {
		q += " AND t.assignee_id = ?"
		args = append(args, aid)
	}
	if st := c.Query("status"); st != "" {
		q += " AND t.status = ?"
		args = append(args, st)
	}
	q += " ORDER BY t.created_at DESC LIMIT 500"

	rows, err := s.db.Query(q, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	out := []models.Task{}
	for rows.Next() {
		t := scanTaskRow(rows)
		if t != nil {
			out = append(out, *t)
		}
	}
	c.JSON(http.StatusOK, out)
}

func (s *Server) handleCreateTask(c *gin.Context) {
	var req taskReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Status == "" {
		req.Status = models.TaskTodo
	}
	if req.Priority == "" {
		req.Priority = models.PriorityMedium
	}
	task := models.Task{
		ID:            uuid.NewString(),
		ProjectID:     req.ProjectID,
		Title:         req.Title,
		Description:   req.Description,
		Status:        req.Status,
		Priority:      req.Priority,
		AssigneeID:    req.AssigneeID,
		CreatedByID:   auth.CurrentUserID(c),
		DueDate:       req.DueDate,
		EstimateHours: req.EstimateHours,
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
	}
	_, err := s.db.Exec(`
		INSERT INTO tasks (id, project_id, title, description, status, priority,
		                   assignee_id, created_by_id, due_date, estimate_hours, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		task.ID, task.ProjectID, task.Title, task.Description, string(task.Status), string(task.Priority),
		nullableStr(task.AssigneeID), task.CreatedByID, task.DueDate, task.EstimateHours,
		task.CreatedAt, task.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	full := s.loadTask(task.ID)
	c.JSON(http.StatusCreated, full)
}

func (s *Server) handleUpdateTask(c *gin.Context) {
	id := c.Param("id")
	existing := s.loadTask(id)
	if existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}
	var req taskReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Title != "" {
		existing.Title = req.Title
	}
	existing.Description = req.Description
	if req.Status != "" {
		existing.Status = req.Status
		if req.Status == models.TaskDone && existing.CompletedAt == nil {
			now := time.Now().UTC()
			existing.CompletedAt = &now
		} else if req.Status != models.TaskDone {
			existing.CompletedAt = nil
		}
	}
	if req.Priority != "" {
		existing.Priority = req.Priority
	}
	existing.AssigneeID = req.AssigneeID
	existing.DueDate = req.DueDate
	existing.EstimateHours = req.EstimateHours
	existing.UpdatedAt = time.Now().UTC()

	_, err := s.db.Exec(`
		UPDATE tasks SET title=?, description=?, status=?, priority=?, assignee_id=?,
		       due_date=?, estimate_hours=?, updated_at=?, completed_at=? WHERE id=?`,
		existing.Title, existing.Description, string(existing.Status), string(existing.Priority),
		nullableStr(existing.AssigneeID), existing.DueDate, existing.EstimateHours,
		existing.UpdatedAt, existing.CompletedAt, existing.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, s.loadTask(id))
}

func (s *Server) handleDeleteTask(c *gin.Context) {
	res, err := s.db.Exec(`DELETE FROM tasks WHERE id = ?`, c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}
	c.Status(http.StatusNoContent)
}

// ---- helpers ----

func (s *Server) loadTask(id string) *models.Task {
	row := s.db.QueryRow(`
		SELECT t.id, t.project_id, p.name, p.color, t.title, t.description, t.status, t.priority,
		       t.assignee_id, u.full_name, u.color, t.created_by_id, t.due_date,
		       t.estimate_hours, t.created_at, t.updated_at, t.completed_at
		FROM tasks t
		JOIN projects p ON p.id = t.project_id
		LEFT JOIN users u ON u.id = t.assignee_id
		WHERE t.id = ?`, id)
	return scanTaskRow(row)
}

// scanTaskRow handles both *sql.Row and *sql.Rows for shared scanning logic.
type scanner interface {
	Scan(dest ...any) error
}

func scanTaskRow(r scanner) *models.Task {
	var t models.Task
	var status, priority string
	var assignee, assigneeName, assigneeColor sql.NullString
	var due, completed sql.NullTime
	var estimate sql.NullFloat64
	err := r.Scan(&t.ID, &t.ProjectID, &t.ProjectName, &t.ProjectColor,
		&t.Title, &t.Description, &status, &priority,
		&assignee, &assigneeName, &assigneeColor, &t.CreatedByID, &due,
		&estimate, &t.CreatedAt, &t.UpdatedAt, &completed)
	if err != nil {
		return nil
	}
	t.Status = models.TaskStatus(status)
	t.Priority = models.TaskPriority(priority)
	if assignee.Valid { v := assignee.String; t.AssigneeID = &v }
	t.AssigneeName = assigneeName.String
	t.AssigneeColor = assigneeColor.String
	if due.Valid { v := due.Time; t.DueDate = &v }
	if completed.Valid { v := completed.Time; t.CompletedAt = &v }
	if estimate.Valid { v := estimate.Float64; t.EstimateHours = &v }
	return &t
}

func nullableStr(s *string) any {
	if s == nil || *s == "" {
		return nil
	}
	return *s
}

// limitArg parses ?limit=N safely.
func limitArg(c *gin.Context, def, max int) int {
	v := c.Query("limit")
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n <= 0 {
		return def
	}
	if n > max {
		return max
	}
	return n
}
