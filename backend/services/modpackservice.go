package services

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"

	"dex/backend/download"
)

type ModpackService struct{ backend *download.ModpackService }

func NewModpackService() *ModpackService {
	return &ModpackService{backend: download.NewModpackService()}
}

type ModpackPreview struct {
	Size          int64  `json:"size"`
	Platform      string `json:"platform"`
	Directory     bool   `json:"directory"`
	Name          string `json:"name"`
	Minecraft     string `json:"minecraft"`
	Loader        string `json:"loader"`
	LoaderVersion string `json:"loaderVersion"`
	Error         string `json:"error"`
}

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
		info, err := download.ReadVersionDirectory(path)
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
		preview.Platform = download.PreviewPlatform(archive)
	}
	return preview
}

func (s *ModpackService) ProcessModpackFromPath(path, mode, templateID string) (string, error) {
	return s.backend.ProcessModpackFromPath(path, mode, templateID)
}
func (s *ModpackService) ProcessModpack(buffer []byte, filename, mode, templateID string) (string, error) {
	return s.backend.ProcessModpack(buffer, filename, mode, templateID)
}
