package services

import "dex/backend/utils"

type ConfigService struct{ backend *utils.ConfigService }

// HasJava checks for any runnable local Java; loader-specific requirements are checked during installation.
func (s *ConfigService) HasJava() bool {
	_, err := utils.FindJava(1)
	return err == nil
}

func NewConfigService() *ConfigService                      { return &ConfigService{backend: utils.NewConfigService()} }
func (s *ConfigService) LoadConfig(data string) error       { return s.backend.LoadConfig(data) }
func (s *ConfigService) SaveConfig() error                  { return s.backend.SaveConfig() }
func (s *ConfigService) UpdateConfig(key string, value any) { s.backend.UpdateConfig(key, value) }
func (s *ConfigService) GetConfig() string                  { return s.backend.GetConfig() }
func (s *ConfigService) GetConfigValue(key string) any      { return s.backend.GetConfigValue(key) }
