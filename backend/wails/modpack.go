package wails

import "dex/backend/modpack"

type ModpackService struct{}

func NewModpackService() *ModpackService { return &ModpackService{} }
func (s *ModpackService) PreviewModpack(path string) modpack.ModpackPreview {
	return modpack.NewModpackService().PreviewModpack(path)
}
func (s *ModpackService) ProcessModpackFromPath(path, mode, template string) (string, error) {
	return modpack.NewModpackService(modpackOptions()).ProcessModpackFromPath(path, mode, template)
}
func (s *ModpackService) ProcessModpack(buffer []byte, filename, mode, template string) (string, error) {
	return modpack.NewModpackService(modpackOptions()).ProcessModpack(buffer, filename, mode, template)
}
