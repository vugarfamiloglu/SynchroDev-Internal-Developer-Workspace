export type Role = 'admin' | 'developer';

export interface User {
  id: string;
  email: string;
  full_name: string;
  role: Role;
  is_active: boolean;
  color: string;
  created_at: string;
  last_seen_at: string | null;
}

export interface AccessKey {
  id: string;
  user_id: string;
  user_email?: string;
  label: string;
  prefix: string;
  expires_at: string | null;
  revoked_at: string | null;
  last_used_at: string | null;
  created_at: string;
}

export type ProjectStatus = 'planning' | 'in_progress' | 'on_hold' | 'completed';

export interface Project {
  id: string;
  name: string;
  description: string;
  status: ProjectStatus;
  color: string;
  start_date: string;
  planned_end_date: string | null;
  actual_end_date: string | null;
  created_at: string;
  updated_at: string;
  repositories?: Repository[];
  members?: User[];
  task_counts?: TaskCounts;
}

export interface Repository {
  id: string;
  project_id: string;
  full_name: string;
  default_branch: string;
  url: string;
  created_at: string;
}

export interface TaskCounts {
  todo: number;
  in_progress: number;
  review: number;
  done: number;
  total: number;
}

export type TaskStatus = 'todo' | 'in_progress' | 'review' | 'done';
export type TaskPriority = 'low' | 'medium' | 'high' | 'urgent';

export interface Task {
  id: string;
  project_id: string;
  project_name?: string;
  project_color?: string;
  title: string;
  description: string;
  status: TaskStatus;
  priority: TaskPriority;
  assignee_id: string | null;
  assignee_name?: string;
  assignee_color?: string;
  created_by_id: string;
  due_date: string | null;
  estimate_hours: number | null;
  created_at: string;
  updated_at: string;
  completed_at: string | null;
  time_logged_seconds?: number;
}

export interface TimeEntry {
  id: string;
  user_id: string;
  user_name?: string;
  task_id: string | null;
  task_title?: string;
  note: string;
  started_at: string;
  ended_at: string | null;
  duration_seconds: number;
}

export interface GHBranch {
  name: string;
  is_default: boolean;
  head_sha: string;
  head_msg: string;
  head_at: string;
  author: string;
}

export interface GHCommit {
  sha: string;
  message: string;
  author: string;
  url: string;
  at: string;
}

export interface GHPullRequest {
  number: number;
  title: string;
  author: string;
  status: 'open' | 'merged' | 'closed';
  reviewed: boolean;
  url: string;
  opened_at: string;
  updated_at: string;
}

export interface GHUserActivity {
  username: string;
  days: number;
  commits: number;
  prs_opened: number;
  prs_merged: number;
  reviews: number;
  recent_commits?: GHCommit[];
}

export interface WorkspaceProject {
  project: Project;
  branches: Array<{
    repo_full_name: string;
    branches: GHBranch[];
    open_prs: GHPullRequest[];
    recent_commits: GHCommit[];
  }>;
  open_prs: number;
}

export interface DevDashboard {
  stats: {
    open_tasks: number;
    overdue_tasks: number;
    completed_this_week: number;
    hours_this_week: number;
    hours_today: number;
  };
  today_tasks: Task[];
  upcoming_tasks: Task[];
  recent_entries: TimeEntry[];
  running_timer: TimeEntry | null;
}

export interface WorkspaceCard {
  user: User;
  active_tasks: number;
  overdue_tasks: number;
  hours_this_week: number;
  current_timer: TimeEntry | null;
  github_activity: GHUserActivity | null;
}

export interface GanttRow {
  id: string;
  name: string;
  color: string;
  status: string;
  start: string;
  end: string;
  is_forecast: boolean;
  progress_pct: number;
}

export interface PerformanceRow {
  user: User;
  hours_logged: number;
  tasks_completed: number;
  commits: number;
  prs_merged: number;
}
