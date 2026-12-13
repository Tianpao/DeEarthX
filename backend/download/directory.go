package download

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"dex/backend/platform"
)

// ReadVersionDirectory reads only <directory>/<directory>.json. Versions come
// exclusively from patches, not launcher metadata, inheritance or directory names.
func ReadVersionDirectory(directory string) (*platform.ModpackInfo, error) {
	directory = filepath.Clean(directory)
	name := filepath.Base(directory)
	data, err := os.ReadFile(filepath.Join(directory, name+".json"))
	if err != nil {
		return nil, fmt.Errorf("无法读取版本 JSON %s.json: %w", name, err)
	}
	var version struct {
		Patches []struct {
			ID      string `json:"id"`
			Version string `json:"version"`
		} `json:"patches"`
	}
	if err := json.Unmarshal(data, &version); err != nil {
		return nil, fmt.Errorf("版本 JSON 格式无效: %w", err)
	}
	info := &platform.ModpackInfo{}
	for _, patch := range version.Patches {
		switch patch.ID {
		case "game":
			if info.Minecraft != "" || strings.TrimSpace(patch.Version) == "" {
				return nil, fmt.Errorf("patches 中 game 版本为空或重复")
			}
			info.Minecraft = patch.Version
		case "forge", "fabric", "neoforge":
			if info.Loader != "" || strings.TrimSpace(patch.Version) == "" {
				return nil, fmt.Errorf("patches 中加载器版本为空或存在多个加载器")
			}
			info.Loader, info.LoaderVersion = patch.ID, patch.Version
		}
	}
	if info.Minecraft == "" {
		return nil, fmt.Errorf("版本 JSON 的 patches 中缺少 game 版本")
	}
	if info.Loader == "" {
		return nil, fmt.Errorf("版本 JSON 的 patches 中缺少 forge、fabric 或 neoforge 加载器版本")
	}
	return info, nil
}

func skipVersionEntry(relative, name string) bool {
	normalized := strings.ToLower(filepath.ToSlash(relative))
	return normalized == strings.ToLower(name+".json") ||
		normalized == strings.ToLower(name+".jar") ||
		normalized == ".hmcl" || strings.HasPrefix(normalized, ".hmcl/") ||
		isBlacklistedEntry("overrides/"+filepath.ToSlash(relative))
}

// canonicalImportPath resolves existing ancestors too, so a not-yet-created
// destination cannot hide overlap with the source behind a symlink/junction.
func canonicalImportPath(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(absolute)
	if os.IsNotExist(err) {
		parent := filepath.Dir(absolute)
		if parent != absolute {
			resolved, err = canonicalImportPath(parent)
			resolved = filepath.Join(resolved, filepath.Base(absolute))
		}
	}
	return resolved, err
}

func validateDirectoryDestination(source, destination string) error {
	source, err := canonicalImportPath(source)
	if err != nil {
		return err
	}
	destination, err = canonicalImportPath(destination)
	if err != nil {
		return err
	}
	// Case-insensitive comparison is intentionally conservative on every OS.
	source, destination = strings.ToLower(source), strings.ToLower(destination)
	for _, pair := range [][2]string{{source, destination}, {destination, source}} {
		relative, err := filepath.Rel(pair[0], pair[1])
		if err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return fmt.Errorf("导入源目录与输出目录不能相同或互相包含")
		}
	}
	return nil
}

// CopyVersionDirectory copies game files directly, sharing the archive blacklist.
// Source links are skipped and rooted file access prevents links in the output
// from escaping the instance. Existing files are never overwritten.
func CopyVersionDirectory(source, destination string, progressFn func(UnzipProgress)) error {
	if err := validateDirectoryDestination(source, destination); err != nil {
		return err
	}
	sourceRoot, err := os.OpenRoot(source)
	if err != nil {
		return err
	}
	defer sourceRoot.Close()
	name := filepath.Base(filepath.Clean(source))
	var entries []string
	err = fs.WalkDir(sourceRoot.FS(), ".", func(relative string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if relative == "." {
			return nil
		}
		if skipVersionEntry(relative, name) || entry.Type()&os.ModeSymlink != 0 {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !entry.IsDir() && !entry.Type().IsRegular() {
			return nil
		}
		entries = append(entries, relative)
		return nil
	})
	if err != nil {
		return fmt.Errorf("读取游戏目录失败: %w", err)
	}
	if err := os.MkdirAll(destination, 0o755); err != nil {
		return err
	}
	targetRoot, err := os.OpenRoot(destination)
	if err != nil {
		return err
	}
	defer targetRoot.Close()
	for index, relative := range entries {
		entry, err := sourceRoot.Stat(relative)
		if err != nil {
			return err
		}
		if entry.IsDir() {
			err = targetRoot.MkdirAll(relative, 0o755)
		} else {
			err = copyVersionFile(sourceRoot, targetRoot, relative)
		}
		if err != nil {
			return fmt.Errorf("复制 %s 失败: %w", relative, err)
		}
		if progressFn != nil {
			progressFn(UnzipProgress{FileName: relative, Total: len(entries), Current: index + 1})
		}
	}
	return nil
}

func copyVersionFile(source, destination *os.Root, relative string) error {
	if err := destination.MkdirAll(filepath.Dir(relative), 0o755); err != nil {
		return err
	}
	input, err := source.Open(relative)
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := destination.OpenFile(relative, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if os.IsExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(output, input)
	closeErr := output.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}
