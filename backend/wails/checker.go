package wails

import "dex/backend/checker"

type ModCheckService struct{}

func NewModCheckService() *ModCheckService { return &ModCheckService{} }
func (s *ModCheckService) CheckMods(folder string) ([]checker.ModCheckResult, error) {
	return checker.NewModCheckService(checkerOptions()).CheckModsWithProgress(folder, func(p checker.FilterProgress) { emitEvent("modcheck_progress", p) })
}
func (s *ModCheckService) InspectMixins(folder string) ([]checker.ModMixinInspection, error) {
	return checker.NewModCheckService(checkerOptions()).InspectMixins(folder)
}
func (s *ModCheckService) MoveInspectedMods(folder string, names []string) (checker.MoveResult, error) {
	return checker.NewModCheckService(checkerOptions()).MoveInspectedMods(folder, names)
}
