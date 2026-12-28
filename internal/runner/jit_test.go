package runner

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

const jitScript = `#!/bin/bash
echo "args $*" > ../seen
echo "hook $ACTIONS_RUNNER_HOOK_JOB_STARTED" >> ../seen
echo "nice $(nice)" >> ../seen
echo "cpus $(nproc)" >> ../seen
env | sed 's/^/env /' >> ../seen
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
	root := filepath.Join(r.root, "work", "_fallback")
	seen, _ := os.ReadFile(filepath.Join(root, "seen"))
	for _, want := range []string{"args --jitconfig CONFIG\n", "hook /usr/local/bin/fallback-job-started.sh\n", "nice 19\n"} {
		if !strings.Contains(string(seen), want) {
			t.Errorf("run.sh saw\n%s\nlacking %q", seen, want)
		}
	}
	if n := runtime.NumCPU(); n > 4 && !strings.Contains(string(seen), "cpus 4\n") {
		t.Errorf("run.sh saw %d CPUs, want 4:\n%s", n, seen)
	}
	if _, err := os.Stat(filepath.Join(root, "runner")); !os.IsNotExist(err) {
		t.Error("the runner copy is still there after the job")
	}
	if out := r.out.String(); !strings.Contains(out, "[you/site, fallback] 2026-12-01 10:00:01Z: Running job: e2e\n") {
		t.Errorf("log:\n%s", out)
	}
}

func TestAJITRunnerStartsFromAFreshCopy(t *testing.T) {
	r := newRig(t, "#!/bin/bash\nls -a > ../files\n")
	dir := filepath.Join(r.root, "work", "_fallback", "runner")
	os.MkdirAll(filepath.Join(dir, "_work"), 0o755)
	os.WriteFile(filepath.Join(dir, ".runner"), []byte("{}"), 0o644)
	os.WriteFile(filepath.Join(dir, "_work", "left-over"), []byte("x"), 0o644)

	if err := r.sup.RunJIT(t.Context(), "you/site", "CONFIG", func(string) {}); err != nil {
		t.Fatal(err)
	}

	files, _ := os.ReadFile(filepath.Join(r.root, "work", "_fallback", "files"))
	if strings.Contains(string(files), ".runner") || strings.Contains(string(files), "_work") || !strings.Contains(string(files), "run.sh") {
		t.Errorf("run.sh found\n%s", files)
	}
}

func TestAJITJobSeesNoneOfTheContainersEnvironment(t *testing.T) {
	t.Setenv("ACCESS_TOKEN", "github_pat_secret")
	t.Setenv("ANDROID_HOME", "/cache/android-sdk")
	t.Setenv("LANG", "C.UTF-8")
	r := newRig(t, idleScript)
	r.sup.paths.Hook = "/hook.sh"

	cmd := r.sup.jitCommand(t.TempDir(), "CONFIG", nil)

	var keys []string
	for _, kv := range cmd.Env {
		keys = append(keys, strings.SplitN(kv, "=", 2)[0])
	}
	if got := strings.Join(keys, " "); got != "PATH HOME TMPDIR LANG ACTIONS_RUNNER_HOOK_JOB_STARTED" {
		t.Errorf("environment: %s", got)
	}
	if !slices.Contains(cmd.Env, "ACTIONS_RUNNER_HOOK_JOB_STARTED=/hook.sh") {
		t.Errorf("environment: %v", cmd.Env)
	}
}

func TestAJITJobGetsTheHomeOfItsUser(t *testing.T) {
	r := newRig(t, idleScript)
	cmd := r.sup.jitCommand(t.TempDir(), "CONFIG", &account{uid: 990, gid: 990, home: "/home/fallback"})
	if !slices.Contains(cmd.Env, "HOME=/home/fallback") {
		t.Errorf("environment: %v", cmd.Env)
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

func TestAJITJobKeepsToTheLastFourCPUs(t *testing.T) {
	for n, want := range map[int]string{1: "", 4: "", 6: "2-5", 32: "28-31"} {
		if got := jobCPUs(n); got != want {
			t.Errorf("jobCPUs(%d) = %q, want %q", n, got, want)
		}
	}
}
