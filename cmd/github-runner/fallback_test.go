package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func envOf(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

func TestFallbackConfigHasDefaults(t *testing.T) {
	cfg, notes := fallbackConfig(envOf(map[string]string{"FALLBACK_REPOS": "you/site, app"}), "you", "GitHub-Runner")

	if len(notes) != 0 {
		t.Errorf("notes: %v", notes)
	}
	if strings.Join(cfg.Repos, " ") != "you/site you/app" || cfg.Label != "fallback" || cfg.Variable != "CI_RUNNER" ||
		cfg.Busy != 18 || cfg.Wait != 2*time.Minute || cfg.Name != "GitHub-Runner" {
		t.Errorf("cfg = %+v", cfg)
	}
}

func TestFallbackConfigReadsItsVariables(t *testing.T) {
	cfg, notes := fallbackConfig(envOf(map[string]string{
		"FALLBACK_REPOS": "you/site", "FALLBACK_LABEL": "bottich", "FALLBACK_VARIABLE": "RUNNER",
		"FALLBACK_BUSY": "15", "FALLBACK_WAIT": "300",
	}), "", "GitHub-Runner")

	if len(notes) != 0 {
		t.Errorf("notes: %v", notes)
	}
	if cfg.Label != "bottich" || cfg.Variable != "RUNNER" || cfg.Busy != 15 || cfg.Wait != 5*time.Minute {
		t.Errorf("cfg = %+v", cfg)
	}
}

func TestFallbackConfigSaysWhatItCannotRead(t *testing.T) {
	cfg, notes := fallbackConfig(envOf(map[string]string{
		"FALLBACK_REPOS": "site you/app", "FALLBACK_BUSY": "many", "FALLBACK_LABEL": "self-hosted",
	}), "", "GitHub-Runner")

	if strings.Join(cfg.Repos, " ") != "you/app" || cfg.Busy != 18 || cfg.Label != "fallback" {
		t.Errorf("cfg = %+v", cfg)
	}
	want := []string{`"site" has no owner.`, "FALLBACK_LABEL", "FALLBACK_BUSY"}
	if len(notes) != len(want) {
		t.Fatalf("notes: %q", notes)
	}
	for i, w := range want {
		if !strings.Contains(notes[i], w) {
			t.Errorf("note %d = %q, want it to mention %q", i, notes[i], w)
		}
	}
}

func TestNoFallbackRepositoriesMeansNoFallback(t *testing.T) {
	cfg, _ := fallbackConfig(envOf(nil), "you", "GitHub-Runner")
	if len(cfg.Repos) != 0 {
		t.Errorf("repos = %v", cfg.Repos)
	}
}

func TestJobStarted(t *testing.T) {
	tests := []struct {
		event   string
		payload string
		code    int
		says    string
	}{
		{"push", "push.json", 0, ""},
		{"pull_request", "pull_request_same_repo.json", 0, ""},
		{"pull_request", "pull_request_fork.json", 1, "::error::This job cannot run on the fallback runner: this pull request comes from stranger/site"},
		{"pull_request_target", "pull_request_target.json", 1, "::error::This job cannot run on the fallback runner: pull_request_target events do not run here."},
	}
	for _, tt := range tests {
		t.Run(tt.payload, func(t *testing.T) {
			var out strings.Builder
			code := jobStarted(envOf(map[string]string{
				"GITHUB_EVENT_NAME": tt.event,
				"GITHUB_REPOSITORY": "you/site",
				"GITHUB_EVENT_PATH": filepath.Join("..", "..", "internal", "fallback", "testdata", tt.payload),
			}), &out)
			if code != tt.code || !strings.HasPrefix(out.String(), tt.says) {
				t.Errorf("exit %d, said %q", code, out.String())
			}
		})
	}
}

func TestJobStartedRefusesAJobWithoutItsEvent(t *testing.T) {
	var out strings.Builder
	code := jobStarted(envOf(map[string]string{
		"GITHUB_EVENT_NAME": "pull_request",
		"GITHUB_REPOSITORY": "you/site",
		"GITHUB_EVENT_PATH": filepath.Join(t.TempDir(), "missing.json"),
	}), &out)
	if code != 1 || !strings.Contains(out.String(), "::error::") {
		t.Errorf("exit %d, said %q", code, out.String())
	}
}

func TestTheHookScriptCallsTheCheck(t *testing.T) {
	script, err := os.ReadFile(filepath.Join("..", "..", "rootfs", "usr", "local", "bin", "fallback-job-started.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(script), "exec /usr/local/bin/github-runner job-started\n") {
		t.Errorf("script:\n%s", script)
	}
}
