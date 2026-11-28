package services

import "dex/backend/information"

type SponsorService struct{ backend *information.SponsorService }

func NewSponsorService() *SponsorService {
	return &SponsorService{backend: information.NewSponsorService()}
}
func (s *SponsorService) SponsorAd() any { return s.backend.SponsorAd() }
