//go:build !windows

package runner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAJITJobRunsAsTheFallbackUser(t *testing.T) {
	r := newRig(t, idleScript)
	cmd := r.sup.jitCommand(t.TempDir(), "CONFIG", &account{uid: 990, gid: 991, home: "/home/fallback"})

	c := cmd.SysProcAttr.Credential
	if c == nil || c.Uid != 990 || c.Gid != 991 || len(c.Groups) != 0 || c.NoSetGroups {
		t.Errorf("credential = %+v", c)
	}
	if !cmd.SysProcAttr.Setpgid {
		t.Error("the runner has no process group of its own")
	}
}

func TestTheFallbackFolderIsClosedToOthers(t *testing.T) {
	r := newRig(t, "#!/bin/bash\n")
	r.sup.paths.Cache = filepath.Join(r.root, "cache")
	os.Mkdir(r.sup.paths.Cache, 0o777)
	os.Chmod(r.sup.paths.Cache, 0o777)
	if err := r.sup.RunJIT(t.Context(), "you/site", "CONFIG", func(string) {}); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(filepath.Join(r.root, "work", "_fallback"))
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o700 {
		t.Errorf("mode = %v", st.Mode())
	}
	if st, _ := os.Stat(r.sup.paths.Cache); st.Mode().Perm() != 0o770 {
		t.Errorf("the cache has mode %v", st.Mode().Perm())
	}
}

func TestARepositorysFoldersAreClosedToOthers(t *testing.T) {
	r := newRig(t, idleScript, "you/website")
	r.sup.Start()
	r.waitFor(t, "idle", func(s State) bool { return s.Status == StatusIdle })

	for path, want := range map[string]os.FileMode{
		filepath.Join(r.root, "runners"):                 0o755,
		filepath.Join(r.root, "runners", "you__website"): 0o700,
		filepath.Join(r.root, "work"):                    0o755,
		filepath.Join(r.root, "work", "you__website"):    0o700,
	} {
		st, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if st.Mode().Perm() != want {
			t.Errorf("%s: mode %v, want %v", path, st.Mode().Perm(), want)
		}
	}
}
