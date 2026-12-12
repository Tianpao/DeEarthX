package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

var (
	overrideDir string
	defaultDir  string
	defaultOnce sync.Once
)

// SetAppDir overrides the application data directory (used by CLI tools).
func SetAppDir(dir string) {
	overrideDir = dir
}

// GetAppDir returns the directory used for config.json and logs.
// It prefers the executable's directory so a portable install keeps its data
// next to the binary, and falls back to the per-user config directory when
// that location is not writable (e.g. installed under Program Files).
func GetAppDir() string {
	if overrideDir != "" {
		return overrideDir
	}
	defaultOnce.Do(func() {
		if exe, err := os.Executable(); err == nil {
			dir := filepath.Dir(exe)
			if isWritableDir(dir) {
				defaultDir = dir
				return
			}
		}
		if configDir, err := os.UserConfigDir(); err == nil {
			defaultDir = filepath.Join(configDir, "DeEarthX")
			return
		}
		wd, _ := os.Getwd()
		defaultDir = wd
	})
	return defaultDir
}

// isWritableDir reports whether a file can be created inside dir.
func isWritableDir(dir string) bool {
	f, err := os.CreateTemp(dir, ".deearthx-write-test-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

// ExecPromise runs a shell command in the given working directory and returns an error on failure.
func ExecPromise(command string, cwd ...string) error {
	dir := ""
	if len(cwd) > 0 {
		dir = cwd[0]
	}

	output, err := runShellCommand(command, dir)
	if err != nil {
		return fmt.Errorf("command failed: %s\noutput: %s\nerror: %w", command, string(output), err)
	}

	return nil
}

// VersionCompare compares two dotted version strings.
// Returns 1 if v1 > v2, -1 if v1 < v2, 0 if equal.
// Non-numeric segments are treated as 0.
func VersionCompare(v1, v2 string) int {
	parts1 := strings.Split(v1, ".")
	parts2 := strings.Split(v2, ".")

	maxLen := len(parts1)
	if len(parts2) > maxLen {
		maxLen = len(parts2)
	}

	for i := 0; i < maxLen; i++ {
		var n1, n2 int
		if i < len(parts1) {
			n1, _ = strconv.Atoi(parts1[i])
		}
		if i < len(parts2) {
			n2, _ = strconv.Atoi(parts2[i])
		}

		switch {
		case n1 > n2:
			return 1
		case n1 < n2:
			return -1
		}
	}

	return 0
}
