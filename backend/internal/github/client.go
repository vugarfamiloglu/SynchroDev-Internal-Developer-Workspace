package github

import "time"

// Client is the surface the rest of SynchroDev uses to talk to "GitHub".
// Implementations: mock (seeded fake data, default) and real (GitHub App,
// stubbed for now — fill it in when wiring a production org).
//
// Every method takes a fullName ("owner/repo") so the caller doesn't need
// to know how the implementation maps IDs.
type Client interface {
	// Repository metadata.
	GetRepo(fullName string) (*Repo, error)

	// Branches with their HEAD commit info.
	ListBranches(fullName string) ([]Branch, error)

	// Recent commits on a branch (or default branch if empty).
	ListCommits(fullName, branch string, limit int) ([]Commit, error)

	// Pull requests with status info.
	ListPullRequests(fullName, state string, limit int) ([]PullRequest, error)

	// Per-user activity across all known repos in the last N days. Returns
	// a small summary the admin monitoring page can render without 50 round-trips.
	ActivityForUser(username string, days int) (*UserActivity, error)
}

type Repo struct {
	FullName      string    `json:"full_name"`
	DefaultBranch string    `json:"default_branch"`
	URL           string    `json:"url"`
	Description   string    `json:"description,omitempty"`
	OpenIssues    int       `json:"open_issues"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Branch struct {
	Name      string    `json:"name"`
	IsDefault bool      `json:"is_default"`
	HeadSHA   string    `json:"head_sha"`
	HeadMsg   string    `json:"head_msg"`
	HeadAt    time.Time `json:"head_at"`
	Author    string    `json:"author"`
}

type Commit struct {
	SHA     string    `json:"sha"`
	Message string    `json:"message"`
	Author  string    `json:"author"`
	URL     string    `json:"url"`
	At      time.Time `json:"at"`
}

type PRStatus string

const (
	PROpen   PRStatus = "open"
	PRMerged PRStatus = "merged"
	PRClosed PRStatus = "closed"
)

type PullRequest struct {
	Number   int       `json:"number"`
	Title    string    `json:"title"`
	Author   string    `json:"author"`
	Status   PRStatus  `json:"status"`
	Reviewed bool      `json:"reviewed"`
	URL      string    `json:"url"`
	OpenedAt time.Time `json:"opened_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UserActivity struct {
	Username     string         `json:"username"`
	Days         int            `json:"days"`
	Commits      int            `json:"commits"`
	PRsOpened    int            `json:"prs_opened"`
	PRsMerged    int            `json:"prs_merged"`
	Reviews      int            `json:"reviews"`
	RecentCommits []Commit      `json:"recent_commits,omitempty"`
}
