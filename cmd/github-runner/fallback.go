package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/junkerderprovinz/github-runner/internal/config"
	"github.com/junkerderprovinz/github-runner/internal/fallback"
)

// fallbackConfig reads the FALLBACK_ variables. Unlike the other settings
// they are read at every start and never saved, so the container settings
// are the one place to change them. The notes say what could not be read.
func fallbackConfig(env func(string) string, owner, name string) (fallback.Config, []string) {
	var notes []string
	repos, bad := config.ParseRepos(env("FALLBACK_REPOS"), owner)
	for _, err := range bad {
		notes = append(notes, "FALLBACK_REPOS: "+err.Error())
	}
	cfg := fallback.Config{Repos: repos, Label: "fallback", Variable: "CI_RUNNER", Busy: 18, Wait: 2 * time.Minute, Name: name}

	if v := strings.TrimSpace(env("FALLBACK_LABEL")); v != "" {
		if hostedLabel(v) {
			notes = append(notes, fmt.Sprintf("FALLBACK_LABEL %q is a label GitHub uses itself, so it stays %q.", v, cfg.Label))
		} else {
			cfg.Label = v
		}
	}
	if v := strings.TrimSpace(env("FALLBACK_VARIABLE")); v != "" {
		cfg.Variable = v
	}
	number := func(key string, set func(int)) {
		v := env(key)
		if v == "" {
			return
		}
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			set(n)
			return
		}
		notes = append(notes, fmt.Sprintf("%s %q is not a whole number above 0, so the default stays.", key, v))
	}
	number("FALLBACK_BUSY", func(n int) { cfg.Busy = n })
	number("FALLBACK_WAIT", func(n int) { cfg.Wait = time.Duration(n) * time.Second })
	return cfg, notes
}

// hostedLabel reports whether GitHub already gives label a meaning. A
// fallback runner with such a label could take jobs meant for GitHub's own
// runners, or for the persistent ones.
func hostedLabel(label string) bool {
	l := strings.ToLower(label)
	switch l {
	case "self-hosted", "linux", "x64", "arm64", "windows", "macos":
		return true
	}
	for _, prefix := range []string{"ubuntu-", "windows-", "macos-"} {
		if strings.HasPrefix(l, prefix) {
			return true
		}
	}
	return false
}

// jobStarted is the check the fallback runner's hook runs before each job.
// It has the job's environment, and a non-zero exit fails the job before
// any of its steps run.
func jobStarted(env func(string) string, out io.Writer) int {
	payload, err := os.ReadFile(env("GITHUB_EVENT_PATH"))
	if err == nil {
		err = fallback.CheckEvent(env("GITHUB_EVENT_NAME"), env("GITHUB_REPOSITORY"), payload)
	}
	if err != nil {
		fmt.Fprintf(out, "::error::This job cannot run on the fallback runner: %v.\n", err)
		return 1
	}
	return 0
}
