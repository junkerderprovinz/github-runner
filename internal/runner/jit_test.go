package runner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const jitScript = `#!/bin/bash
echo "args $*" > args
echo "hook $ACTIONS_RUNNER_HOOK_JOB_STARTED" >> args
echo "nice $(nice)" >> args
mkdir -p _work/site && touch _work/site/left-over
echo "2026-12-01 10:00:00Z: Listening for Jobs"
echo "2026-12-01 10:00:01Z: Running job: e2e"
echo "2026-12-01 10:00:02Z: Job e2e completed with result: Succeeded"
`

func TestAJITRunnerRunsOneJob(t *testing.T) {
	r := newRig(t, jitScript)
	r.sup.paths.Hook = "/usr/local/bin/fallback-job-started.sh"
	var jobs []string

	err := r.sup.RunJIT(t.Context(), "you/site", "CONFIG", func(job string) { jobs = append(jobs, job) })
	if err != nil {
		t.Fatal(err)
	}

	if strings.Join(jobs, ",") != "e2e" {
		t.Errorf("started with %v", jobs)
	}
	dir := filepath.Join(r.root, "runners", "_fallback")
	args, _ := os.ReadFile(filepath.Join(dir, "args"))
	for _, want := range []string{"args --jitconfig CONFIG\n", "hook /usr/local/bin/fallback-job-started.sh\n", "nice 19\n"} {
		if !strings.Contains(string(args), want) {
			t.Errorf("run.sh saw\n%s\nlacking %q", args, want)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "_work")); !os.IsNotExist(err) {
		t.Error("the work folder is still there after the job")
	}
	if out := r.out.String(); !strings.Contains(out, "[you/site, fallback] 2026-12-01 10:00:01Z: Running job: e2e\n") {
		t.Errorf("log:\n%s", out)
	}
}

func TestAJITRunnerStartsWithoutOldCredentials(t *testing.T) {
	r := newRig(t, idleScript)
	dir := filepath.Join(r.root, "runners", "_fallback")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "run.sh"), []byte("#!/bin/bash\nls -a > files\n"), 0o755)
	os.WriteFile(filepath.Join(dir, ".runner"), []byte("{}"), 0o644)
	os.WriteFile(filepath.Join(dir, ".credentials"), []byte("{}"), 0o644)

	if err := r.sup.RunJIT(t.Context(), "you/site", "CONFIG", func(string) {}); err != nil {
		t.Fatal(err)
	}

	files, _ := os.ReadFile(filepath.Join(dir, "files"))
	if strings.Contains(string(files), ".runner") || strings.Contains(string(files), ".credentials") {
		t.Errorf("run.sh found\n%s", files)
	}
}

func TestStoppingAJITRunnerEndsIt(t *testing.T) {
	r := newRig(t, idleScript)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- r.sup.RunJIT(ctx, "you/site", "CONFIG", func(string) {}) }()
	time.Sleep(300 * time.Millisecond)

	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the runner kept running")
	}
}
