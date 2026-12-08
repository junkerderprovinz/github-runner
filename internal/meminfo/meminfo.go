// Package meminfo reads how much memory the container uses from its cgroup.
package meminfo

import (
	"bufio"
	"bytes"
	"errors"
	"io/fs"
	"strconv"
	"strings"
)

type Usage struct {
	Used  uint64 `json:"used"`
	Limit uint64 `json:"limit"`
}

// Read returns the memory in use, counted like docker stats without the page
// cache the kernel can drop, and the cgroup limit, which is never more than
// the host has. fsys is rooted at /.
func Read(fsys fs.FS) (Usage, error) {
	current, err := number(fsys, "sys/fs/cgroup/memory.current")
	if err != nil {
		return Usage{}, err
	}
	stat, err := fs.ReadFile(fsys, "sys/fs/cgroup/memory.stat")
	if err != nil {
		return Usage{}, err
	}
	info, err := fs.ReadFile(fsys, "proc/meminfo")
	if err != nil {
		return Usage{}, err
	}
	host, ok := lookup(info, "MemTotal:")
	if !ok {
		return Usage{}, errors.New("proc/meminfo has no MemTotal")
	}
	host *= 1024
	u := Usage{Used: current, Limit: host}
	if inactive, ok := lookup(stat, "inactive_file"); ok && inactive < current {
		u.Used -= inactive
	}
	if max, err := number(fsys, "sys/fs/cgroup/memory.max"); err == nil && max < host {
		u.Limit = max
	}
	return u, nil
}

func number(fsys fs.FS, name string) (uint64, error) {
	b, err := fs.ReadFile(fsys, name)
	if err != nil {
		return 0, err
	}
	return strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64)
}

func lookup(b []byte, key string) (uint64, bool) {
	s := bufio.NewScanner(bytes.NewReader(b))
	for s.Scan() {
		f := strings.Fields(s.Text())
		if len(f) >= 2 && f[0] == key {
			v, err := strconv.ParseUint(f[1], 10, 64)
			return v, err == nil
		}
	}
	return 0, false
}
