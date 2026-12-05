package main

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// host answers the commands joinKVM runs the way a container with the given
// /etc/group and /dev/kvm would, and records them.
type host struct {
	answers map[string]string
	failing map[string]string
	ran     []string
}

func (h *host) run(name string, args ...string) ([]byte, error) {
	line := strings.Join(append([]string{name}, args...), " ")
	h.ran = append(h.ran, line)
	if out, ok := h.failing[line]; ok {
		return []byte(out), errors.New("exit status 1")
	}
	if out, ok := h.answers[line]; ok {
		return []byte(out), nil
	}
	return nil, errors.New("exit status 2")
}

func TestNoDeviceSaysNothing(t *testing.T) {
	h := &host{}
	if got := joinKVM(h.run); got != "" {
		t.Errorf("joinKVM = %q", got)
	}
}

func TestADeviceOfTheRootGroupStaysWithRoot(t *testing.T) {
	h := &host{answers: map[string]string{"stat -c %g /dev/kvm": "0\n"}}
	got := joinKVM(h.run)
	if !strings.Contains(got, "root group") {
		t.Errorf("joinKVM = %q", got)
	}
	if slices.ContainsFunc(h.ran, func(l string) bool { return strings.HasPrefix(l, "usermod") }) {
		t.Errorf("ran %q", h.ran)
	}
}

func TestTheRunnerJoinsTheGroupThatOwnsTheDevice(t *testing.T) {
	h := &host{answers: map[string]string{
		"stat -c %g /dev/kvm":      "100\n",
		"getent group 100":         "users:x:100:\n",
		"usermod -aG users runner": "",
	}}
	got := joinKVM(h.run)
	want := "The runner user may use /dev/kvm as a member of the group users (gid 100)."
	if got != want {
		t.Errorf("joinKVM = %q, want %q", got, want)
	}
}

func TestAFreeGidGoesToTheKvmGroup(t *testing.T) {
	h := &host{answers: map[string]string{
		"stat -c %g /dev/kvm":    "992\n",
		"groupmod -g 992 kvm":    "",
		"usermod -aG kvm runner": "",
	}}
	if got := joinKVM(h.run); !strings.Contains(got, "group kvm (gid 992)") {
		t.Errorf("joinKVM = %q", got)
	}
}

func TestAFailedJoinIsReported(t *testing.T) {
	h := &host{
		answers: map[string]string{
			"stat -c %g /dev/kvm": "100\n",
			"getent group 100":    "users:x:100:\n",
		},
		failing: map[string]string{"usermod -aG users runner": "usermod: user 'runner' does not exist\n"},
	}
	got := joinKVM(h.run)
	if !strings.Contains(got, "group users (gid 100)") || !strings.Contains(got, "user 'runner' does not exist") {
		t.Errorf("joinKVM = %q", got)
	}
}
