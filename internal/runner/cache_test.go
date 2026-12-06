package runner

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

type commands struct {
	ran  []string
	fail bool
}

func (c *commands) run(name string, args ...string) ([]byte, error) {
	c.ran = append(c.ran, strings.Join(append([]string{name}, args...), " "))
	if c.fail {
		return []byte("chown: changing ownership of '/cache/x': Operation not permitted\n"), errors.New("exit status 1")
	}
	return nil, nil
}

func TestAMissingCacheIsLeftAlone(t *testing.T) {
	c := &commands{}
	if err := handOver(filepath.Join(t.TempDir(), "cache"), c.run); err != nil {
		t.Fatal(err)
	}
	if len(c.ran) != 0 {
		t.Fatalf("ran %q", c.ran)
	}
}

func TestEverythingInTheCacheGoesToTheRunnerUser(t *testing.T) {
	dir := t.TempDir()
	c := &commands{}
	if err := handOver(dir, c.run); err != nil {
		t.Fatal(err)
	}
	want := "find " + dir + " ( ! -user runner -o ! -group runner ) -exec chown -h runner:runner {} +"
	if len(c.ran) != 1 || c.ran[0] != want {
		t.Fatalf("ran %q, want %q", c.ran, want)
	}
}

func TestACacheThatCannotBeHandedOverSaysWhy(t *testing.T) {
	c := &commands{fail: true}
	err := handOver(t.TempDir(), c.run)
	if err == nil || !strings.Contains(err.Error(), "Operation not permitted") {
		t.Fatalf("got %v", err)
	}
}
