package runner

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// handOver gives the runner user whatever in dir it does not own yet, so jobs
// can write to a freshly mounted cache. Files it already owns are only looked
// at, which keeps later starts quick even with a full Android SDK.
func handOver(dir string, run func(string, ...string) ([]byte, error)) error {
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	out, err := run("find", dir, "(", "!", "-user", "runner", "-o", "!", "-group", "runner", ")",
		"-exec", "chown", "-h", "runner:runner", "{}", "+")
	if err != nil {
		return fmt.Errorf("%s cannot be handed to the runner user: %s", dir, bytes.TrimSpace(out))
	}
	return nil
}
