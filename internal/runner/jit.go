package runner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// RunJIT runs a just-in-time runner for one job of repo and returns once it
// ends. It runs at the lowest CPU priority, so the persistent runners come
// first, and with the hook that refuses untrusted events.
func (s *Supervisor) RunJIT(ctx context.Context, repo, config string, started func(job string)) error {
	asRoot := s.cfg.Get().RunAsRoot
	dir := filepath.Join(s.paths.Runners, "_fallback")
	// The work folder is the runner's default, _work inside its copy, since
	// the just-in-time config already names it. Every job starts with an
	// empty one, whichever repository the last job came from.
	r := &runner{name: repo, dir: dir, work: filepath.Join(dir, "_work")}
	os.RemoveAll(r.work)
	defer os.RemoveAll(r.work)
	if err := s.prepare(ctx, r, asRoot); err != nil {
		return err
	}
	forget(dir)

	cmd := s.command(context.Background(), dir, asRoot, "nice", "-n", "19", "bash", "./run.sh", "--jitconfig", config)
	cmd.Env = append(cmd.Env, "ACTIONS_RUNNER_HOOK_JOB_STARTED="+s.paths.Hook)
	lines := &lineWriter{emit: func(line string) {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			return
		}
		s.print("[" + repo + ", fallback] " + line)
		if e := readLine(line); e.kind == jobStarted {
			started(e.job)
		}
	}}
	cmd.Stdout, cmd.Stderr = lines, lines
	cmd.WaitDelay = time.Minute
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var err error
	select {
	case err = <-done:
	case <-ctx.Done():
		s.halt(cmd, done)
		err = ctx.Err()
	}
	lines.flush()
	return err
}
