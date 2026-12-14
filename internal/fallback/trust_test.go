package fallback

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTrusted(t *testing.T) {
	tests := []struct {
		name     string
		event    string
		headRepo string
		want     bool
	}{
		{"push", "push", "you/site", true},
		{"release", "release", "you/site", true},
		{"manual run", "workflow_dispatch", "you/site", true},
		{"schedule", "schedule", "you/site", true},
		{"pull request from a branch of the repository", "pull_request", "you/site", true},
		{"pull request whose head differs only in case", "pull_request", "You/Site", true},
		{"pull request from a fork", "pull_request", "stranger/site", false},
		{"pull request from a deleted fork", "pull_request", "", false},
		{"pull_request_target, even from a branch", "pull_request_target", "you/site", false},
		{"comment", "issue_comment", "you/site", false},
		{"run after another workflow", "workflow_run", "you/site", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Trusted(tt.event, "you/site", tt.headRepo); got != tt.want {
				t.Errorf("Trusted(%q, you/site, %q) = %v, want %v", tt.event, tt.headRepo, got, tt.want)
			}
		})
	}
}

func TestCheckEvent(t *testing.T) {
	tests := []struct {
		event   string
		payload string
		ok      bool
	}{
		{"push", "push.json", true},
		{"pull_request", "pull_request_same_repo.json", true},
		{"pull_request", "pull_request_fork.json", false},
		{"pull_request", "pull_request_deleted_fork.json", false},
		{"pull_request_target", "pull_request_target.json", false},
		{"issue_comment", "issue_comment.json", false},
	}
	for _, tt := range tests {
		t.Run(tt.payload, func(t *testing.T) {
			payload, err := os.ReadFile(filepath.Join("testdata", tt.payload))
			if err != nil {
				t.Fatal(err)
			}
			err = CheckEvent(tt.event, "you/site", payload)
			if (err == nil) != tt.ok {
				t.Errorf("CheckEvent(%s) = %v, want ok %v", tt.payload, err, tt.ok)
			}
		})
	}
}

func TestCheckEventRefusesWhatItCannotRead(t *testing.T) {
	if err := CheckEvent("pull_request", "you/site", []byte("{")); err == nil {
		t.Error("a broken payload passed")
	}
}

func TestCheckEventSaysWhy(t *testing.T) {
	payload, _ := os.ReadFile(filepath.Join("testdata", "pull_request_fork.json"))
	err := CheckEvent("pull_request", "you/site", payload)
	want := "this pull request comes from stranger/site, and only pull requests from branches of you/site may run here"
	if err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
}
