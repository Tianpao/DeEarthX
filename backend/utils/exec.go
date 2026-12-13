package utils

import (
	"fmt"
	"os"
	"path/filepath"
)

// WriteScript provides the shared BAT/SH file-writing mechanism only.
func WriteScript(directory, name, content string, mode os.FileMode) error {
	return os.WriteFile(filepath.Join(directory, name), []byte(content), mode)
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
