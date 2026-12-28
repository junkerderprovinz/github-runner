package runner

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// account is the user the fallback runner and its jobs run as.
type account struct {
	uid, gid uint32
	home     string
}

func lookupAccount(name string) (*account, error) {
	u, err := user.Lookup(name)
	if err != nil {
		return nil, err
	}
	uid, err := strconv.ParseUint(u.Uid, 10, 32)
	if err != nil {
		return nil, err
	}
	gid, err := strconv.ParseUint(u.Gid, 10, 32)
	if err != nil {
		return nil, err
	}
	return &account{uid: uint32(uid), gid: uint32(gid), home: u.HomeDir}, nil
}

// RunJIT runs a just-in-time runner for one job of repo and returns once it
// ends. The runner runs as the fallback user, at the lowest CPU priority, with
// a short environment and the hook that refuses untrusted events.
func (s *Supervisor) RunJIT(ctx context.Context, repo, config string, started func(job string)) error {
	var acct *account
	if s.paths.FallbackUser != "" {
		var err error
		if acct, err = lookupAccount(s.paths.FallbackUser); err != nil {
			return fmt.Errorf("the user %s for the fallback runner is missing: %w", s.paths.FallbackUser, err)
		}
		if err := clearLeftovers(acct); err != nil {
			return fmt.Errorf("what the last job left behind cannot be removed: %w", err)
		}
	}
	root := filepath.Join(s.paths.Work, "_fallback")
	dir := filepath.Join(root, "runner")
	if err := s.freshCopy(ctx, root, dir, acct); err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if acct != nil {
		defer func() {
			if err := clearLeftovers(acct); err != nil {
				s.Say("What the last fallback job left behind cannot be removed: %v.", err)
			}
		}()
	}

	cmd := s.jitCommand(dir, config, acct)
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

// freshCopy gives every job a new copy of the runner and an empty temp folder,
// so nothing a job changed reaches the next one. The files are hard links that
// stay root's, while the folders belong to the fallback user, so the runner
// can write its settings, logs and work folder there.
func (s *Supervisor) freshCopy(ctx context.Context, root, dir string, acct *account) error {
	if err := os.RemoveAll(root); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(root, "tmp"), 0o700); err != nil {
		return err
	}
	if out, err := exec.CommandContext(ctx, "cp", "-al", s.paths.Home, dir).CombinedOutput(); err != nil {
		return fmt.Errorf("the runner cannot be copied: %s", bytes.TrimSpace(out))
	}
	// The persistent runners share the cache, the fallback user does not.
	if st, err := os.Stat(s.paths.Cache); err == nil {
		os.Chmod(s.paths.Cache, st.Mode().Perm()&^0o007)
	}
	if acct == nil {
		return nil
	}
	// cp makes every folder anew and keeps its owner, so a folder root made in
	// the runner's home, such as _diag, would stay closed to the runner.
	return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		return os.Chown(p, int(acct.uid), int(acct.gid))
	})
}

// jitCommand builds the runner's command. Its environment is a short list,
// so a job never sees the token or the settings the container was started
// with.
func (s *Supervisor) jitCommand(dir, config string, acct *account) *exec.Cmd {
	args := []string{"nice", "-n", "19", "bash", "./run.sh", "--jitconfig", config}
	// Test runners start a worker per CPU they see, and on a host with many
	// cores and little free memory that many workers get the job killed.
	if cpus := jobCPUs(runtime.NumCPU()); cpus != "" {
		args = append([]string{"taskset", "-c", cpus}, args...)
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	home := os.Getenv("HOME")
	if acct != nil {
		home = acct.home
	}
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + home, "TMPDIR=" + filepath.Join(filepath.Dir(dir), "tmp")}
	for _, k := range []string{"LANG", "TZ"} {
		if v := os.Getenv(k); v != "" {
			cmd.Env = append(cmd.Env, k+"="+v)
		}
	}
	cmd.Env = append(cmd.Env, "ACTIONS_RUNNER_HOOK_JOB_STARTED="+s.paths.Hook)
	ownGroup(cmd)
	if acct != nil {
		runAs(cmd, acct.uid, acct.gid)
	}
	// Something a job left running in the background can hold the output
	// pipe open after the runner itself has gone.
	cmd.WaitDelay = time.Minute
	return cmd
}

// jobCPUs is the taskset list of the last four CPUs, or empty when the host
// has no more than four.
func jobCPUs(n int) string {
	if n <= 4 {
		return ""
	}
	return fmt.Sprintf("%d-%d", n-4, n-1)
}
