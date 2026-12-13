package utils

import (
	"os"
	"path/filepath"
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
