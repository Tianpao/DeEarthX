package wails

import "dex/backend/checker/platform"

type Galaxy struct{ backend *platform.Galaxy }

func NewGalaxy() *Galaxy                                { return &Galaxy{backend: platform.NewGalaxy()} }
func (s *Galaxy) ExtractModIDs(paths []string) []string { return s.backend.ExtractModIDs(paths) }
func (s *Galaxy) SubmitModIDs(modType string, ids []string) error {
	return s.backend.SubmitModIDs(modType, ids)
}
