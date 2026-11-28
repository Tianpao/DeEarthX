package services

import "dex/backend/download"

type ModpackService struct{ backend *download.ModpackService }

func NewModpackService() *ModpackService {
	return &ModpackService{backend: download.NewModpackService()}
}
func (s *ModpackService) ProcessModpackFromPath(path, mode, templateID string) (string, error) {
	return s.backend.ProcessModpackFromPath(path, mode, templateID)
}
func (s *ModpackService) ProcessModpack(buffer []byte, filename, mode, templateID string) (string, error) {
	return s.backend.ProcessModpack(buffer, filename, mode, templateID)
}
