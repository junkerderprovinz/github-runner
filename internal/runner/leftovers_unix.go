//go:build !windows

package runner

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// sharedDirs are the folders every user of the image may write to. A smoke
// test in build.yml fails when the image gets another one.
var sharedDirs = []string{"/tmp", "/var/tmp", "/dev/shm", "/dev/mqueue", "/run/lock", "/var/lib/php/sessions"}

// clearLeftovers ends every process of the fallback user, empties its home
// folder and deletes its files in the folders all users share. It relies on
// the fallback running one job at a time.
func clearLeftovers(acct *account) error {
	if err := endProcesses(acct); err != nil {
		return err
	}
	entries, err := os.ReadDir(acct.home)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if err := os.RemoveAll(filepath.Join(acct.home, e.Name())); err != nil {
			return err
		}
	}
	if err := os.Chmod(acct.home, 0o700); err != nil {
		return err
	}
	for _, dir := range sharedDirs {
		if err := removeOwned(dir, acct.uid); err != nil {
			return err
		}
	}
	return nil
}

// endProcesses returns once no process runs as the user any more. The signal
// is sent as that user to all of its processes in one call, so one that keeps
// forking cannot slip past it as it could past a list of process ids.
func endProcesses(acct *account) error {
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		// A process of the same user can stop this one, hence the timeout.
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		cmd := exec.CommandContext(ctx, "bash", "-c", "kill -KILL -1; ipcrm --all; true")
		cmd.Dir = "/"
		cmd.Env = []string{"PATH=" + os.Getenv("PATH")}
		ownGroup(cmd)
		runAs(cmd, acct.uid, acct.gid)
		err := cmd.Run()
		cancel()
		if err == nil && !hasProcess(acct.uid) {
			return nil
		}
	}
	return fmt.Errorf("processes of the user with the id %d cannot be ended", acct.uid)
}

func hasProcess(uid uint32) bool {
	id := strconv.FormatUint(uint64(uid), 10)
	files, _ := filepath.Glob("/proc/[0-9]*/status")
	return slices.ContainsFunc(files, func(file string) bool {
		// A process that has ended since has no file to read.
		status, _ := os.ReadFile(file)
		for line := range strings.Lines(string(status)) {
			if ids, ok := strings.CutPrefix(line, "Uid:"); ok {
				return slices.Contains(strings.Fields(ids), id)
			}
		}
		return false
	})
}

// removeOwned deletes what the user owns below dir. Other jobs work in the
// same folders, so a file may vanish on the way, and a folder closed to other
// users is skipped because the user cannot have left anything inside.
func removeOwned(dir string, uid uint32) error {
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		var info fs.FileInfo
		if err == nil {
			info, err = d.Info()
		}
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if info.Sys().(*syscall.Stat_t).Uid == uid {
			if err := os.RemoveAll(p); err != nil {
				return err
			}
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() && info.Mode().Perm()&0o001 == 0 {
			return fs.SkipDir
		}
		return nil
	})
}
