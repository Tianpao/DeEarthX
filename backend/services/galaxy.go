package services

import "dex/backend/dearth/strategies"

type Galaxy struct{ backend *strategies.Galaxy }

func NewGalaxy() *Galaxy                                { return &Galaxy{backend: strategies.NewGalaxy()} }
func (s *Galaxy) ExtractModIDs(paths []string) []string { return s.backend.ExtractModIDs(paths) }
func (s *Galaxy) SubmitModIDs(modType string, ids []string) error {
	return s.backend.SubmitModIDs(modType, ids)
}
