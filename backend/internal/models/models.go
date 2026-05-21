package models

import "time"

// Role determines what the user can access.
//   admin     — full control (admin panel)
//   developer — own workspace + assigned tasks only
type Role string

const (
	RoleAdmin     Role = "admin"
	RoleDeveloper Role = "developer"
)

type User struct {
	ID         string     `json:"id"`
	Email      string     `json:"email"`
	FullName   string     `json:"full_name"`
	Role       Role       `json:"role"`
	IsActive   bool       `json:"is_active"`
	Color      string     `json:"color"`        // assigned for avatars/charts
	CreatedAt  time.Time  `json:"created_at"`
	LastSeenAt *time.Time `json:"last_seen_at,omitempty"`
}

// AccessKey — what a developer uses on first login.
// Plaintext is shown to admin once on creation; only the bcrypt hash is stored.
type AccessKey struct {
	ID         string     `json:"id"`
	UserID     string     `json:"user_id"`
	UserEmail  string     `json:"user_email,omitempty"`
	Label      string     `json:"label"` // human-friendly description (e.g. "laptop")
	Prefix     string     `json:"prefix"` // first 6 chars of the plaintext, shown in admin UI for identification
	KeyHash    string     `json:"-"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

type ProjectStatus string

const (
	ProjectPlanning   ProjectStatus = "planning"
	ProjectInProgress ProjectStatus = "in_progress"
	ProjectOnHold     ProjectStatus = "on_hold"
	ProjectCompleted  ProjectStatus = "completed"
)

type Project struct {
	ID             string        `json:"id"`
	Name           string        `json:"name"`
	Description    string        `json:"description"`
	Status         ProjectStatus `json:"status"`
	Color          string        `json:"color"` // shown on Gantt rows
	StartDate      time.Time     `json:"start_date"`
	PlannedEndDate *time.Time    `json:"planned_end_date,omitempty"`
	ActualEndDate  *time.Time    `json:"actual_end_date,omitempty"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`

	// Read-time helpers:
	Repositories []Repository `json:"repositories,omitempty"`
	Members      []User       `json:"members,omitempty"`
	TaskCounts   *TaskCounts  `json:"task_counts,omitempty"`
}

type TaskCounts struct {
	Todo       int `json:"todo"`
	InProgress int `json:"in_progress"`
	Review     int `json:"review"`
	Done       int `json:"done"`
	Total      int `json:"total"`
}

// Repository links a Project to a GitHub repo.
// The same project can have multiple repos.
type Repository struct {
	ID            string    `json:"id"`
	ProjectID     string    `json:"project_id"`
	FullName      string    `json:"full_name"`     // "acme/payments"
	DefaultBranch string    `json:"default_branch"`
	URL           string    `json:"url"`
	CreatedAt     time.Time `json:"created_at"`
}

// ProjectMember — a developer assigned to a project.
type ProjectMember struct {
	ProjectID string    `json:"project_id"`
	UserID    string    `json:"user_id"`
	AddedAt   time.Time `json:"added_at"`
}

type TaskStatus string

const (
	TaskTodo       TaskStatus = "todo"
	TaskInProgress TaskStatus = "in_progress"
	TaskReview     TaskStatus = "review"
	TaskDone       TaskStatus = "done"
)

type TaskPriority string

const (
	PriorityLow    TaskPriority = "low"
	PriorityMedium TaskPriority = "medium"
	PriorityHigh   TaskPriority = "high"
	PriorityUrgent TaskPriority = "urgent"
)

type Task struct {
	ID           string       `json:"id"`
	ProjectID    string       `json:"project_id"`
	ProjectName  string       `json:"project_name,omitempty"`
	ProjectColor string       `json:"project_color,omitempty"`
	Title        string       `json:"title"`
	Description  string       `json:"description"`
	Status       TaskStatus   `json:"status"`
	Priority     TaskPriority `json:"priority"`
	AssigneeID   *string      `json:"assignee_id,omitempty"`
	AssigneeName string       `json:"assignee_name,omitempty"`
	AssigneeColor string      `json:"assignee_color,omitempty"`
	CreatedByID  string       `json:"created_by_id"`
	DueDate      *time.Time   `json:"due_date,omitempty"`
	EstimateHours *float64    `json:"estimate_hours,omitempty"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
	CompletedAt  *time.Time   `json:"completed_at,omitempty"`

	// Read-time helpers:
	TimeLoggedSeconds int `json:"time_logged_seconds,omitempty"`
}

// TimeEntry — one tick of the developer's clock.
// EndedAt nil means "still running".
type TimeEntry struct {
	ID         string     `json:"id"`
	UserID     string     `json:"user_id"`
	UserName   string     `json:"user_name,omitempty"`
	TaskID     *string    `json:"task_id,omitempty"`
	TaskTitle  string     `json:"task_title,omitempty"`
	Note       string     `json:"note,omitempty"`
	StartedAt  time.Time  `json:"started_at"`
	EndedAt    *time.Time `json:"ended_at,omitempty"`
	DurationSeconds int   `json:"duration_seconds"`
}
