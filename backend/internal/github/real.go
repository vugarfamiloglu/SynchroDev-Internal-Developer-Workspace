package github

import "errors"

// RealClient is the placeholder for a GitHub-App-backed implementation.
// Fill these methods in when wiring a real organization:
//   1. Install a GitHub App on the org (https://docs.github.com/en/apps/creating-github-apps).
//   2. Configure GITHUB_APP_ID, GITHUB_APP_PRIVATE_KEY_PATH, GITHUB_INSTALLATION_ID in .env.
//   3. Use a library like github.com/google/go-github + github.com/bradleyfalzon/ghinstallation
//      to mint installation access tokens and call the v3 REST API.
//   4. Drop the github.NewReal(cfg) line into main.go in place of github.NewMock().
//
// We deliberately keep this stub here so swapping in a real client is a 1-line
// change with zero call-site refactor.
type RealClient struct {
	appID           string
	privateKeyPath  string
	installationID  string
}

func NewReal(appID, privateKeyPath, installationID string) *RealClient {
	return &RealClient{appID: appID, privateKeyPath: privateKeyPath, installationID: installationID}
}

var errNotImplemented = errors.New("GitHub App integration is not implemented yet; set GITHUB_MODE=mock or wire RealClient methods")

func (r *RealClient) GetRepo(string) (*Repo, error)                                  { return nil, errNotImplemented }
func (r *RealClient) ListBranches(string) ([]Branch, error)                          { return nil, errNotImplemented }
func (r *RealClient) ListCommits(string, string, int) ([]Commit, error)              { return nil, errNotImplemented }
func (r *RealClient) ListPullRequests(string, string, int) ([]PullRequest, error)    { return nil, errNotImplemented }
func (r *RealClient) ActivityForUser(string, int) (*UserActivity, error)             { return nil, errNotImplemented }
