//go:build !windows

package runner

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// untidyScript says what it finds and then leaves files, a memory segment and
// two processes behind. One ignores every polite signal, the other lives on in
// a new process every few milliseconds.
const untidyScript = `#!/bin/bash
echo "home: $(ls -Am "$HOME")"
echo "temp: $(ls -Am "$TMPDIR")"
echo "shared: $(ls -dm /var/tmp/left-by-ghr-test /dev/shm/left-by-ghr-test 2>/dev/null)"
echo "above: $(ls -Am ..)"
echo "segments: $(ipcs -m | grep ghr-test)"
echo x | tee "$HOME/.npmrc" "$TMPDIR/left" ../left /dev/shm/left-by-ghr-test
mkdir -p "$HOME/.cache/deep" /var/tmp/left-by-ghr-test/deep
chmod 0 "$HOME/.cache"
ipcmk -M 64
setsid bash -c 'trap "" TERM HUP INT; while :; do sleep 0.1; done' >/dev/null 2>&1 &
echo "stubborn $!"
hop() { sleep 0.01; hop & }
hop >/dev/null 2>&1 &
sleep 0.2
`

// newAccount creates a user for the test, since only a user of its own makes
// it safe to end everything that runs under its id.
func newAccount(t *testing.T, name string) *account {
	t.Helper()
	if os.Geteuid() != 0 {
		t.Skip("running a job as another user needs root")
	}
	if out, err := exec.Command("useradd", "--create-home", name).CombinedOutput(); err != nil {
		t.Fatalf("useradd: %v: %s", err, out)
	}
	t.Cleanup(func() { exec.Command("userdel", "--force", "--remove", name).Run() })
	acct, err := lookupAccount(name)
	if err != nil {
		t.Fatal(err)
	}
	return acct
}

func TestAFallbackJobLeavesNothingToTheNext(t *testing.T) {
	acct := newAccount(t, "ghr-test")
	r := newRig(t, untidyScript)
	r.sup.paths.FallbackUser = "ghr-test"
	// The testing package closes its temporary folder to other users.
	os.Chmod(filepath.Dir(r.root), 0o755)

	other := exec.Command("sleep", "60")
	ownGroup(other)
	runAs(other, acct.uid+1, acct.gid)
	if err := other.Start(); err != nil {
		t.Fatal(err)
	}
	otherEnded := make(chan struct{})
	go func() {
		other.Wait()
		close(otherEnded)
	}()
	t.Cleanup(func() { other.Process.Kill() })

	for range 2 {
		if err := r.sup.RunJIT(t.Context(), "you/site", "CONFIG", func(string) {}); err != nil {
			t.Fatal(err)
		}
		if hasProcess(acct.uid) {
			t.Fatal("a process of the job still runs")
		}
	}

	out := r.out.String()
	pids := regexp.MustCompile(`stubborn (\d+)`).FindAllStringSubmatch(out, -1)
	if len(pids) != 2 {
		t.Fatalf("the jobs left %d processes behind, want 2:\n%s", len(pids), out)
	}
	for _, m := range pids {
		pid, _ := strconv.Atoi(m[1])
		if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
			t.Errorf("process %d still runs", pid)
		}
	}
	for what, want := range map[string]string{"home": "", "temp": "", "shared": "", "above": "runner, tmp", "segments": ""} {
		found := regexp.MustCompile(`(?m)\] `+what+`: ?(.*)$`).FindAllStringSubmatch(out, -1)
		if len(found) != 2 {
			t.Errorf("%s was reported %d times, want 2:\n%s", what, len(found), out)
			continue
		}
		for i, m := range found {
			if m[1] != want {
				t.Errorf("job %d found %s %q, want %q", i+1, what, m[1], want)
			}
		}
	}
	select {
	case <-otherEnded:
		t.Error("the process of another user was ended as well")
	default:
	}
}

func TestOnlyFilesOfTheFallbackUserAreRemoved(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("handing files to another user needs root")
	}
	const uid = 61234
	dir := t.TempDir()
	for name, owner := range map[string]int{
		"job/deep/file":     uid,
		"root/file":         0,
		"root/open/left":    uid,
		"closed/repo/build": 0,
	} {
		p := filepath.Join(dir, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("x"), 0o644)
		os.Chown(p, owner, owner)
	}
	os.Chown(filepath.Join(dir, "job"), uid, uid)
	os.Chmod(filepath.Join(dir, "closed"), 0o700)
	os.Symlink(filepath.Join(dir, "root"), filepath.Join(dir, "link"))
	os.Lchown(filepath.Join(dir, "link"), uid, uid)

	if err := removeOwned(dir, uid); err != nil {
		t.Fatal(err)
	}

	for name, want := range map[string]bool{
		"job": false, "link": false, "root/open/left": false,
		"root/file": true, "root/open": true, "closed/repo/build": true,
	} {
		_, err := os.Lstat(filepath.Join(dir, name))
		if (err == nil) != want {
			t.Errorf("%s: there = %v, want %v", name, err == nil, want)
		}
	}
	if err := removeOwned(filepath.Join(dir, "missing"), uid); err != nil {
		t.Errorf("a missing folder: %v", err)
	}
}

func TestAJITJobGetsATempFolderOfItsOwn(t *testing.T) {
	r := newRig(t, "#!/bin/bash\n[ -d \"$TMPDIR\" ] && echo \"temp $TMPDIR\"\n")
	if err := r.sup.RunJIT(t.Context(), "you/site", "CONFIG", func(string) {}); err != nil {
		t.Fatal(err)
	}
	if want := "temp " + filepath.Join(r.root, "work", "_fallback", "tmp"); !strings.Contains(r.out.String(), want) {
		t.Errorf("log lacks %q:\n%s", want, r.out)
	}
}
