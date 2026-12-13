package modpack

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"

	"dex/backend/modpack/platform"
)

// PreviewModpack reads display metadata without extracting the pack.
func (s *ModpackService) PreviewModpack(path string) ModpackPreview {
	preview := ModpackPreview{Size: -1}
	stat, err := os.Stat(path)
	if err != nil {
		preview.Error = err.Error()
		return preview
	}
	if stat.IsDir() {
		preview.Directory = true
		preview.Name = filepath.Base(filepath.Clean(path))
		info, err := platform.ReadMCInstance(path)
		if err != nil {
			preview.Error = err.Error()
		} else {
			preview.Minecraft, preview.Loader, preview.LoaderVersion = info.Minecraft, info.Loader, info.LoaderVersion
		}
		return preview
	}
	ext := strings.ToLower(filepath.Ext(path))
	if ext != ".zip" && ext != ".mrpack" {
		preview.Error = "仅支持 .zip、.mrpack 文件或单个游戏版本文件夹"
		return preview
	}
	file, err := os.Open(path)
	if err != nil {
		return preview
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return preview
	}
	preview.Size = info.Size()
	if archive, err := zip.NewReader(file, preview.Size); err == nil {
		preview.Platform = PreviewPlatform(archive)
	}
	return preview
}
