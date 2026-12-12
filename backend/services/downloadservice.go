package services

import "dex/backend/download"

type DownloadService struct{ backend *download.DownloadService }

func NewDownloadService() *DownloadService {
	return &DownloadService{backend: download.NewDownloadService()}
}
func (s *DownloadService) FetchMcVersions() (*download.McVersionResult, error) {
	return s.backend.FetchMcVersions()
}
func (s *DownloadService) FetchForgePromos() (map[string]download.ForgePromoEntry, error) {
	return s.backend.FetchForgePromos()
}
func (s *DownloadService) FetchForgeVersions(version string) ([]download.ForgeVersionEntry, error) {
	return s.backend.FetchForgeVersions(version)
}
func (s *DownloadService) FetchNeoForgeVersions(version string) ([]download.NeoForgeVersionEntry, error) {
	return s.backend.FetchNeoForgeVersions(version)
}
func (s *DownloadService) FetchFabricVersions(version string) ([]download.FabricVersionEntry, error) {
	return s.backend.FetchFabricVersions(version)
}
func (s *DownloadService) FetchServerVersions(project string) ([]string, error) {
	return s.backend.FetchServerVersions(project)
}
func (s *DownloadService) FetchServerBuilds(project, version string) ([]download.ServerBuildEntry, error) {
	return s.backend.FetchServerBuilds(project, version)
}
func (s *DownloadService) StartInstall(loader, mcVersion, loaderVersion string, autoInstall bool) (string, error) {
	return s.backend.StartInstall(loader, mcVersion, loaderVersion, autoInstall)
}
