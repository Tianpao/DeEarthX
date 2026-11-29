package utils

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

var javaVersionPattern = regexp.MustCompile(`(?m)(?:java|openjdk)\s+version\s+"([^"]+)"`)

// FindJava finds a working Java meeting minMajor, in PATH first, then the
// Windows Java installation directories, then Minecraft's bundled runtimes.
// An outdated or broken installation never prevents checking later candidates.
func FindJava(minMajor int) (string, error) {
	var candidates []string
	name := "java"
	if runtime.GOOS == "windows" {
		name = "java.exe"
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir = strings.Trim(strings.TrimSpace(dir), `"`); dir != "" {
			candidates = append(candidates, filepath.Join(dir, name))
		}
	}
	var roots []string
	if runtime.GOOS == "windows" {
		for _, env := range []string{"ProgramW6432", "ProgramFiles"} {
			if dir := os.Getenv(env); dir != "" {
				roots = append(roots, filepath.Join(dir, "Java"))
			}
		}
		roots = append(roots, `C:\Program Files\Java`)
		appData := os.Getenv("APPDATA")
		if appData == "" {
			if home, err := os.UserHomeDir(); err == nil {
				appData = filepath.Join(home, "AppData", "Roaming")
			}
		}
		if appData != "" {
			roots = append(roots, filepath.Join(appData, ".minecraft", "runtime"))
		}
	}
	return findJava(candidates, roots, name, minMajor, probeJava)
}

func findJava(candidates, roots []string, name string, minMajor int, probe func(string) (int, error)) (string, error) {
	seen := make(map[string]bool)
	check := func(path string) bool {
		path, err := filepath.Abs(path)
		if err != nil {
			return false
		}
		key := path
		if runtime.GOOS == "windows" {
			key = strings.ToLower(key)
		}
		if seen[key] {
			return false
		}
		seen[key] = true
		major, err := probe(path)
		return err == nil && major >= minMajor
	}
	for _, path := range candidates {
		if check(path) {
			return filepath.Abs(path)
		}
	}
	for _, root := range roots {
		var found string
		// WalkDir does not follow directory symlinks, avoiding runtime link loops.
		_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return nil // Missing/inaccessible directories are not fatal.
			}
			if !entry.IsDir() && strings.EqualFold(entry.Name(), name) && check(path) {
				found, _ = filepath.Abs(path)
				return fs.SkipAll
			}
			return nil
		})
		if found != "" {
			return found, nil
		}
	}
	if minMajor > 1 {
		return "", fmt.Errorf("未找到 Java %d 或以上版本，请安装 Java %d+ 后重试", minMajor, minMajor)
	}
	return "", fmt.Errorf("未找到可用的 Java，请安装 Java 后重试")
}

func probeJava(path string) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, path, "-version").CombinedOutput()
	if err != nil {
		return 0, err
	}
	return parseJavaMajor(string(output))
}

func parseJavaMajor(output string) (int, error) {
	match := javaVersionPattern.FindStringSubmatch(output)
	if len(match) != 2 {
		return 0, fmt.Errorf("unrecognized Java version: %s", output)
	}
	version := strings.Split(match[1], ".")
	major := version[0]
	if major == "1" && len(version) > 1 {
		major = version[1]
	}
	parts := strings.FieldsFunc(major, func(r rune) bool { return r < '0' || r > '9' })
	if len(parts) == 0 {
		return 0, fmt.Errorf("invalid Java version: %s", match[1])
	}
	major = parts[0]
	return strconv.Atoi(major)
}

// JavaCommand returns the discovered executable quoted for the host shell.
func JavaCommand(loader string) (string, error) {
	minMajor := 1
	if loader == "forge" || loader == "neoforge" {
		minMajor = 17
	}
	path, err := FindJava(minMajor)
	if err != nil {
		return "", err
	}
	if runtime.GOOS == "windows" {
		return `"` + path + `"`, nil
	}
	return "'" + strings.ReplaceAll(path, "'", "'\"'\"'") + "'", nil
}
