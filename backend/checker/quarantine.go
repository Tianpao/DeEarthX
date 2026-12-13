package checker

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

// MoveInspectedMods moves only explicitly selected regular jars directly inside folderPath.
func (s *ModCheckService) MoveInspectedMods(folderPath string, filenames []string) (MoveResult, error) {
	root, err := filepath.Abs(folderPath)
	if err != nil {
		return MoveResult{}, err
	}
	info, err := os.Stat(root)
	if err != nil {
		return MoveResult{}, err
	}
	if !info.IsDir() {
		return MoveResult{}, fmt.Errorf("请选择模组文件夹")
	}
	destination := filepath.Join(root, ".clientmod")
	if info, err := os.Lstat(destination); err == nil && (!info.IsDir() || info.Mode()&os.ModeSymlink != 0) {
		return MoveResult{}, fmt.Errorf(".clientmod 必须是真实目录")
	} else if err != nil && !os.IsNotExist(err) {
		return MoveResult{}, err
	}
	var paths []string
	seen := map[string]bool{}
	for _, name := range filenames {
		if filepath.Base(name) != name || strings.ContainsAny(name, "/\\:") || !strings.HasSuffix(strings.ToLower(name), ".jar") {
			return MoveResult{}, fmt.Errorf("无效的模组文件名: %s", name)
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		path := filepath.Join(root, name)
		info, err := os.Lstat(path)
		if err != nil {
			return MoveResult{}, err
		}
		if !info.Mode().IsRegular() {
			return MoveResult{}, fmt.Errorf("只能移动普通 JAR 文件: %s", name)
		}
		// Never overwrite a previously quarantined mod with the same name.
		if _, err := os.Lstat(filepath.Join(destination, name)); err == nil {
			return MoveResult{}, fmt.Errorf("目标已存在: %s", name)
		} else if !os.IsNotExist(err) {
			return MoveResult{}, err
		}
		paths = append(paths, path)
	}
	return NewFileOperator(destination).MoveClientSideMods(paths), nil
}

// FileOperator handles moving identified client-side mod files.
type FileOperator struct {
	movePath string
}

func NewFileOperator(movePath string) *FileOperator {
	if !filepath.IsAbs(movePath) {
		abs, _ := filepath.Abs(movePath)
		movePath = abs
	}
	return &FileOperator{movePath: movePath}
}

// MoveClientSideMods moves client-side mod files to the .clientmod directory.
// Uses copy+delete to handle cross-device moves.
func (fo *FileOperator) MoveClientSideMods(clientMods []string) MoveResult {
	result, _ := fo.MoveFiles(clientMods)
	return result
}

// MoveFiles records the actual copy/delete result, including a failed deletion
// after a successful copy. Automatic moves retain their existing overwrite policy.
func (fo *FileOperator) MoveFiles(clientMods []string) (MoveResult, []FileMove) {
	result := MoveResult{}
	moves := make([]FileMove, 0, len(clientMods))
	if len(clientMods) == 0 {
		return result, moves
	}

	if err := os.MkdirAll(fo.movePath, 0o755); err != nil {
		slog.Error("failed to create move directory", "path", fo.movePath, "error", err)
		result.Error = len(clientMods)
		for _, source := range clientMods {
			moves = append(moves, FileMove{Source: source, Target: filepath.Join(fo.movePath, filepath.Base(source)), Status: "error", Err: err})
		}
		return result, moves
	}

	for _, sourcePath := range clientMods {
		move := FileMove{Source: sourcePath, Target: filepath.Join(fo.movePath, filepath.Base(sourcePath))}
		absSource := sourcePath
		if !filepath.IsAbs(absSource) {
			absSource, _ = filepath.Abs(absSource)
		}
		if _, err := os.Stat(absSource); os.IsNotExist(err) {
			result.Skipped++
			move.Status = "skipped"
			moves = append(moves, move)
			continue
		}
		targetPath := filepath.Join(fo.movePath, filepath.Base(absSource))
		if err := copyFile(absSource, targetPath); err != nil {
			slog.Error("failed to copy file", "source", absSource, "error", err)
			result.Error++
			move.Status, move.Err = "error", err
			moves = append(moves, move)
			continue
		}
		if err := os.Remove(absSource); err != nil {
			slog.Error("failed to remove original file", "source", absSource, "error", err)
			result.Error++
			move.Status, move.Err = "error", err
			moves = append(moves, move)
			continue
		}
		result.Success++
		move.Status = "success"
		moves = append(moves, move)
	}

	return result, moves
}

func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}
