package wails

import (
	"fmt"
	"os"
	"path/filepath"

	"dex/backend/modloader"
	"dex/backend/modloader/platform"
	"dex/backend/utils"
)

type DownloadService struct{ versions *platform.Versions }

func NewDownloadService() *DownloadService {
	return &DownloadService{versions: platform.NewVersions(false)}
}
func (s *DownloadService) FetchMcVersions() (*platform.McVersionResult, error) {
	s.versions.SetMirror(installOptions().BMCLAPI)
	return s.versions.FetchMcVersions()
}
func (s *DownloadService) FetchForgePromos() (map[string]platform.ForgePromoEntry, error) {
	return s.versions.FetchForgePromos()
}
func (s *DownloadService) FetchForgeVersions(version string) ([]platform.ForgeVersionEntry, error) {
	return s.versions.FetchForgeVersions(version)
}
func (s *DownloadService) FetchNeoForgeVersions(version string) ([]platform.NeoForgeVersionEntry, error) {
	return s.versions.FetchNeoForgeVersions(version)
}
func (s *DownloadService) FetchFabricVersions(version string) ([]platform.FabricVersionEntry, error) {
	return s.versions.FetchFabricVersions(version)
}
func (s *DownloadService) FetchServerVersions(project string) ([]string, error) {
	return s.versions.FetchServerVersions(project)
}
func (s *DownloadService) FetchServerBuilds(project, version string) ([]platform.ServerBuildEntry, error) {
	return s.versions.FetchServerBuilds(project, version)
}
func (s *DownloadService) StartInstall(loader, minecraft, version string, auto bool) (string, error) {
	options := installOptions()
	options.Versions = s.versions
	return modloader.StartInstall(loader, minecraft, version, auto, options)
}

func (s *DownloadService) OpenInstallFolder(path string) error {
	name := filepath.Base(path)
	if !filepath.IsLocal(name) || path != filepath.Join(utils.GetAppDir(), "instance", name) {
		return fmt.Errorf("invalid install directory")
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("not an install directory: %s", path)
	}
	return openFolder(path)
}
