// Package services contains the explicit Wails frontend API boundary.
// Business logic remains in the domain packages; only these services are bound.
package services

import (
	"dex/backend/dearth"
	"dex/backend/dearth/types"
)

type ModCheckService struct{ backend *dearth.ModCheckService }

func NewModCheckService() *ModCheckService {
	return &ModCheckService{backend: dearth.NewModCheckService()}
}
func (s *ModCheckService) CheckMods(folder string) ([]dearth.ModCheckResult, error) {
	return s.backend.CheckMods(folder)
}
func (s *ModCheckService) InspectMixins(folder string) ([]dearth.ModMixinInspection, error) {
	return s.backend.InspectMixins(folder)
}
func (s *ModCheckService) MoveInspectedMods(folder string, filenames []string) (types.MoveResult, error) {
	return s.backend.MoveInspectedMods(folder, filenames)
}
