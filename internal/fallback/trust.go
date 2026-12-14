package fallback

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// trustedEvents are the events only people with write access to a repository
// can set off. A pull request counts only when it comes from a branch of the
// repository itself, see Trusted.
var trustedEvents = []string{"push", "release", "workflow_dispatch", "schedule", "pull_request"}

// Trusted reports whether a job started by event in repo may run on the
// fallback runner. headRepo is the repository the code comes from.
func Trusted(event, repo, headRepo string) bool {
	if !slices.Contains(trustedEvents, event) {
		return false
	}
	return event != "pull_request" || strings.EqualFold(headRepo, repo)
}

// CheckEvent is Trusted for a job that has started, with the event payload
// the runner hands it. The error says why the job may not run.
func CheckEvent(event, repo string, payload []byte) error {
	if !slices.Contains(trustedEvents, event) {
		return fmt.Errorf("%s events do not run here", event)
	}
	if event != "pull_request" {
		return nil
	}
	var p struct {
		PullRequest struct {
			Head struct {
				Repo *struct {
					FullName string `json:"full_name"`
				} `json:"repo"`
			} `json:"head"`
		} `json:"pull_request"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return fmt.Errorf("the event cannot be read: %w", err)
	}
	head := p.PullRequest.Head.Repo
	if head == nil {
		return errors.New("this pull request comes from a repository that is gone")
	}
	if !Trusted(event, repo, head.FullName) {
		return fmt.Errorf("this pull request comes from %s, and only pull requests from branches of %s may run here", head.FullName, repo)
	}
	return nil
}
