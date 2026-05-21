package github

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// MockClient generates deterministic-but-realistic fake data so the platform
// is usable without a real GitHub integration. Same repo name always returns
// the same shape of data (hashed to a seed), so refreshes don't shuffle.
type MockClient struct{}

func NewMock() *MockClient { return &MockClient{} }

func (m *MockClient) GetRepo(fullName string) (*Repo, error) {
	r := seed(fullName)
	branches := []string{"main", "master"}
	defBranch := branches[r.Intn(len(branches))]
	return &Repo{
		FullName:      fullName,
		DefaultBranch: defBranch,
		URL:           "https://github.com/" + fullName,
		Description:   pick(r, repoDescriptions),
		OpenIssues:    r.Intn(15),
		UpdatedAt:     time.Now().Add(-time.Duration(r.Intn(48)) * time.Hour),
	}, nil
}

func (m *MockClient) ListBranches(fullName string) ([]Branch, error) {
	r := seed(fullName)
	repo, _ := m.GetRepo(fullName)
	count := 3 + r.Intn(5)
	names := []string{repo.DefaultBranch}
	for i := 0; i < count-1; i++ {
		names = append(names, pick(r, branchNames))
	}
	names = dedup(names)

	out := make([]Branch, 0, len(names))
	for i, name := range names {
		out = append(out, Branch{
			Name:      name,
			IsDefault: i == 0,
			HeadSHA:   shortSHA(fullName + name),
			HeadMsg:   pick(r, commitMessages),
			HeadAt:    time.Now().Add(-time.Duration(r.Intn(72)) * time.Hour),
			Author:    pick(r, authors),
		})
	}
	return out, nil
}

func (m *MockClient) ListCommits(fullName, branch string, limit int) ([]Commit, error) {
	if limit <= 0 {
		limit = 10
	}
	r := seed(fullName + ":" + branch)
	out := make([]Commit, 0, limit)
	at := time.Now().Add(-time.Duration(r.Intn(4)) * time.Hour)
	for i := 0; i < limit; i++ {
		out = append(out, Commit{
			SHA:     shortSHA(fullName + branch + fmt.Sprint(i)),
			Message: pick(r, commitMessages),
			Author:  pick(r, authors),
			URL:     "https://github.com/" + fullName + "/commit/" + shortSHA(fullName+branch+fmt.Sprint(i)),
			At:      at,
		})
		at = at.Add(-time.Duration(20+r.Intn(600)) * time.Minute)
	}
	return out, nil
}

func (m *MockClient) ListPullRequests(fullName, state string, limit int) ([]PullRequest, error) {
	if limit <= 0 {
		limit = 8
	}
	r := seed(fullName + ":pr:" + state)
	out := make([]PullRequest, 0, limit)
	for i := 0; i < limit; i++ {
		statuses := []PRStatus{PROpen, PRMerged, PRClosed}
		st := statuses[r.Intn(3)]
		if state == "open" {
			st = PROpen
		}
		openedAt := time.Now().Add(-time.Duration(r.Intn(30*24)) * time.Hour)
		out = append(out, PullRequest{
			Number:    1000 + r.Intn(900),
			Title:     pick(r, prTitles),
			Author:    pick(r, authors),
			Status:    st,
			Reviewed:  r.Intn(2) == 0,
			URL:       "https://github.com/" + fullName + "/pull/" + fmt.Sprint(1000+r.Intn(900)),
			OpenedAt:  openedAt,
			UpdatedAt: openedAt.Add(time.Duration(r.Intn(72)) * time.Hour),
		})
	}
	return out, nil
}

func (m *MockClient) ActivityForUser(username string, days int) (*UserActivity, error) {
	if days <= 0 {
		days = 7
	}
	r := seed("user:" + username)
	commits := r.Intn(20) + 2
	recent := make([]Commit, 0, min(5, commits))
	for i := 0; i < cap(recent); i++ {
		recent = append(recent, Commit{
			SHA:     shortSHA(username + fmt.Sprint(i)),
			Message: pick(r, commitMessages),
			Author:  username,
			At:      time.Now().Add(-time.Duration(r.Intn(days*24)) * time.Hour),
		})
	}
	return &UserActivity{
		Username:      username,
		Days:          days,
		Commits:       commits,
		PRsOpened:     r.Intn(5),
		PRsMerged:     r.Intn(5),
		Reviews:       r.Intn(8),
		RecentCommits: recent,
	}, nil
}

// ---- helpers ----

func seed(s string) *rand.Rand {
	h := sha1.Sum([]byte(s))
	var v int64
	for i := 0; i < 8; i++ {
		v = (v << 8) | int64(h[i])
	}
	return rand.New(rand.NewSource(v))
}

func shortSHA(s string) string {
	h := sha1.Sum([]byte(s))
	return hex.EncodeToString(h[:])[:7]
}

func pick[T any](r *rand.Rand, xs []T) T {
	return xs[r.Intn(len(xs))]
}

func dedup(xs []string) []string {
	seen := map[string]bool{}
	out := xs[:0]
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ---- seed data ----

var repoDescriptions = []string{
	"Payments orchestrator with retry-safe ledger.",
	"Marketing site (Next.js).",
	"Internal admin dashboard.",
	"Order intake API and worker pool.",
	"Customer-facing mobile app (React Native).",
	"Analytics ETL — Postgres → ClickHouse.",
}

var branchNames = []string{
	"feature/checkout-redesign", "fix/null-deref-on-load", "chore/bump-deps",
	"feature/sso-saml", "experiment/edge-caching", "release/2026-Q2",
	"fix/race-on-merge", "feature/audit-log", "refactor/orders-service",
	strings.ToLower("HOTFIX/expired-cert"),
}

var commitMessages = []string{
	"fix: handle nil response from billing API",
	"feat: add CSV export for invoices",
	"chore: bump go.mod dependencies",
	"refactor: extract retry helper into pkg/util",
	"test: cover the new idempotency path",
	"docs: explain webhook retry semantics",
	"perf: cache project lookup in the hot loop",
	"fix: typo in error message",
	"feat: add SAML SSO support",
	"revert: remove half-finished migration",
}

var prTitles = []string{
	"Add CSV export for invoices",
	"Fix race in /checkout under high concurrency",
	"Bump deps + audit fix",
	"Redesign the order detail page",
	"Introduce read-replica routing for analytics queries",
	"Retire the legacy /v1/orders endpoint",
}

var authors = []string{
	"alice", "bob", "carol", "dan", "eve", "frank", "grace", "heidi",
}
