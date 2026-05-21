package db

import "database/sql"

var schema = []string{
	`CREATE TABLE IF NOT EXISTS users (
		id           TEXT PRIMARY KEY,
		email        TEXT NOT NULL UNIQUE,
		full_name    TEXT NOT NULL DEFAULT '',
		role         TEXT NOT NULL DEFAULT 'developer',
		is_active    INTEGER NOT NULL DEFAULT 1,
		color        TEXT NOT NULL DEFAULT '#10b981',
		created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		last_seen_at DATETIME
	);`,

	`CREATE TABLE IF NOT EXISTS access_keys (
		id           TEXT PRIMARY KEY,
		user_id      TEXT NOT NULL,
		label        TEXT NOT NULL DEFAULT '',
		prefix       TEXT NOT NULL DEFAULT '',
		key_hash     TEXT NOT NULL,
		expires_at   DATETIME,
		revoked_at   DATETIME,
		last_used_at DATETIME,
		created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`,
	`CREATE INDEX IF NOT EXISTS idx_keys_user ON access_keys(user_id);`,
	`CREATE INDEX IF NOT EXISTS idx_keys_active ON access_keys(revoked_at, expires_at);`,

	`CREATE TABLE IF NOT EXISTS projects (
		id               TEXT PRIMARY KEY,
		name             TEXT NOT NULL,
		description      TEXT NOT NULL DEFAULT '',
		status           TEXT NOT NULL DEFAULT 'planning',
		color            TEXT NOT NULL DEFAULT '#6366f1',
		start_date       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		planned_end_date DATETIME,
		actual_end_date  DATETIME,
		created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);`,
	`CREATE INDEX IF NOT EXISTS idx_projects_status ON projects(status);`,

	`CREATE TABLE IF NOT EXISTS repositories (
		id             TEXT PRIMARY KEY,
		project_id     TEXT NOT NULL,
		full_name      TEXT NOT NULL,
		default_branch TEXT NOT NULL DEFAULT 'main',
		url            TEXT NOT NULL DEFAULT '',
		created_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
	);`,
	`CREATE UNIQUE INDEX IF NOT EXISTS idx_repos_full_name ON repositories(full_name);`,

	`CREATE TABLE IF NOT EXISTS project_members (
		project_id TEXT NOT NULL,
		user_id    TEXT NOT NULL,
		added_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (project_id, user_id),
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`,

	`CREATE TABLE IF NOT EXISTS tasks (
		id             TEXT PRIMARY KEY,
		project_id     TEXT NOT NULL,
		title          TEXT NOT NULL,
		description    TEXT NOT NULL DEFAULT '',
		status         TEXT NOT NULL DEFAULT 'todo',
		priority       TEXT NOT NULL DEFAULT 'medium',
		assignee_id    TEXT,
		created_by_id  TEXT NOT NULL,
		due_date       DATETIME,
		estimate_hours REAL,
		created_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		completed_at   DATETIME,
		FOREIGN KEY (project_id)    REFERENCES projects(id) ON DELETE CASCADE,
		FOREIGN KEY (assignee_id)   REFERENCES users(id)    ON DELETE SET NULL,
		FOREIGN KEY (created_by_id) REFERENCES users(id)    ON DELETE SET NULL
	);`,
	`CREATE INDEX IF NOT EXISTS idx_tasks_project ON tasks(project_id, status);`,
	`CREATE INDEX IF NOT EXISTS idx_tasks_assignee ON tasks(assignee_id, status);`,
	`CREATE INDEX IF NOT EXISTS idx_tasks_due ON tasks(due_date);`,

	`CREATE TABLE IF NOT EXISTS time_entries (
		id               TEXT PRIMARY KEY,
		user_id          TEXT NOT NULL,
		task_id          TEXT,
		note             TEXT NOT NULL DEFAULT '',
		started_at       DATETIME NOT NULL,
		ended_at         DATETIME,
		duration_seconds INTEGER NOT NULL DEFAULT 0,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE SET NULL
	);`,
	`CREATE INDEX IF NOT EXISTS idx_time_user_started ON time_entries(user_id, started_at DESC);`,
	`CREATE INDEX IF NOT EXISTS idx_time_user_running ON time_entries(user_id, ended_at);`,
}

func Migrate(db *sql.DB) error {
	for _, stmt := range schema {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}
