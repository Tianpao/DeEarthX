package wails

import "dex/backend/template"

type TemplateService struct{ backend *template.TemplateService }

func NewTemplateService() *TemplateService {
	return &TemplateService{backend: template.NewTemplateService()}
}
func (s *TemplateService) GetTemplates() ([]template.Template, error) {
	return s.backend.GetTemplates()
}
func (s *TemplateService) CreateTemplate(name, version, description, author string) (string, error) {
	return s.backend.CreateTemplate(name, version, description, author)
}
func (s *TemplateService) UpdateTemplate(id, name, version, description, author string) error {
	return s.backend.UpdateTemplate(id, name, version, description, author)
}
func (s *TemplateService) DeleteTemplate(id string) error { return s.backend.DeleteTemplate(id) }
func (s *TemplateService) OpenTemplateFolder(id string) error {
	return openTemplateFolder(s.backend.FolderPath(id))
}
