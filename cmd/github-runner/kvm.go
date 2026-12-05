package main

import (
	"fmt"
	"os/exec"
	"strings"
)

func combinedOutput(name string, args ...string) ([]byte, error) {
	return exec.Command(name, args...).CombinedOutput()
}

// joinKVM adds the runner user to the group that owns a mapped /dev/kvm and
// says how that went, or returns "" when no device is mapped. gosu takes the
// groups from /etc/group, so a --group-add on the container does not reach
// the runners.
func joinKVM(run func(string, ...string) ([]byte, error)) string {
	out, err := run("stat", "-c", "%g", "/dev/kvm")
	if err != nil {
		return ""
	}
	gid := strings.TrimSpace(string(out))
	// The root group would open far more than the device.
	if gid == "0" {
		return "/dev/kvm belongs to the root group, so only jobs running as root may use it."
	}
	group := "kvm"
	if line, err := run("getent", "group", gid); err == nil {
		group, _, _ = strings.Cut(string(line), ":")
	} else if _, err := run("groupmod", "-g", gid, "kvm"); err != nil {
		run("groupadd", "-g", gid, "kvm")
	}
	if out, err := run("usermod", "-aG", group, "runner"); err != nil {
		reason := strings.TrimSpace(string(out))
		if reason == "" {
			reason = err.Error()
		}
		return fmt.Sprintf("The runner user could not join the group %s (gid %s) that owns /dev/kvm: %s", group, gid, reason)
	}
	return fmt.Sprintf("The runner user may use /dev/kvm as a member of the group %s (gid %s).", group, gid)
}
