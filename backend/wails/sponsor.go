package wails

import (
	"encoding/json"

	"dex/backend/utils"

	"resty.dev/v3"
)

func NewSponsorService() *SponsorService {
	return &SponsorService{
		cache: utils.NewCache(0),
	}
}

type SponsorService struct {
	cache *utils.Cache
}

type Sponsor struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	ImageURL string `json:"imageUrl"`
	URL      string `json:"url"`
	Tone     string `json:"tone"` // "gold" | "silver" | "bronze"
}

func (super *SponsorService) SponsorAd() any {
	value, _ := super.cache.Get("Sponsor")
	if value != nil {
		return value
	}
	res, _ := resty.New().R().SetHeader("User-Agent", "DeEarthX").Get("https://galaxy.tianpao.top/sponsor/")
	var sponsors []Sponsor
	json.Unmarshal(res.Bytes(), &sponsors)
	super.cache.Set("Sponsor", sponsors)
	return sponsors
}
