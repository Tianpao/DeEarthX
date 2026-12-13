package wails

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"dex/backend/checker"
	"dex/backend/modloader"
	"dex/backend/modpack"
	"dex/backend/utils"
)

var GlobalConfig = newConfigStore()

func newConfigStore() *configStore {
	cs := &configStore{
		data:     make(map[string]any),
		filePath: "",
	}
	return cs
}

type configStore struct {
	data     map[string]any
	filePath string
	mu       sync.RWMutex
}

// LoadConfig parses a JSON string into the in-memory config.
// This is the Wails-bound method called from the frontend.
func (c *configStore) LoadConfig(configData string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	var parsed map[string]any
	if err := json.Unmarshal([]byte(configData), &parsed); err != nil {
		return err
	}
	c.data = parsed

	// Persist to disk if we know the file path
	if c.filePath != "" {
		return c.saveLocked()
	}
	return nil
}

// LoadConfigFromDisk reads config.json from the given directory.
// If the file doesn't exist, it initializes with defaults.
func (c *configStore) LoadConfigFromDisk(dir string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	configPath := filepath.Join(dir, "config.json")
	c.filePath = configPath

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// No config file yet — keep current in-memory data
			// (may have been populated by the frontend already)
			if len(c.data) == 0 {
				c.data = defaultConfig()
			}
			// Create the file so subsequent saves have a target
			_ = c.saveLocked()
			return nil
		}
		return fmt.Errorf("failed to read config file: %w", err)
	}

	var parsed map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}

	// Merge: disk values override in-memory defaults, but any
	// keys present only in memory (e.g. from frontend) are kept.
	c.data = mergeConfig(c.data, parsed)

	return nil
}

// SaveConfig writes the current in-memory config to disk.
func (c *configStore) SaveConfig() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.saveLocked()
}

// saveLocked writes the config to disk. Caller must hold c.mu.
func (c *configStore) saveLocked() error {
	if c.filePath == "" {
		return nil // no path set yet
	}

	b, err := json.MarshalIndent(c.data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	dir := filepath.Dir(c.filePath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	return os.WriteFile(c.filePath, b, 0o644)
}

func (c *configStore) UpdateConfig(key string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()

	parts := strings.Split(key, ".")
	obj := c.data

	for i := 0; i < len(parts)-1; i++ {
		next, ok := obj[parts[i]]
		if !ok {
			newMap := make(map[string]any)
			obj[parts[i]] = newMap
			obj = newMap
		} else if m, ok := next.(map[string]any); ok {
			obj = m
		} else {
			newMap := make(map[string]any)
			obj[parts[i]] = newMap
			obj = newMap
		}
	}

	obj[parts[len(parts)-1]] = value
}

func (c *configStore) GetConfig() string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	b, err := json.Marshal(c.data)
	if err != nil {
		return "{}"
	}
	return string(b)
}

func (c *configStore) GetConfigValue(key string) any {
	c.mu.RLock()
	defer c.mu.RUnlock()

	parts := strings.Split(key, ".")
	var value any = c.data

	for _, part := range parts {
		m, ok := value.(map[string]any)
		if !ok {
			return nil
		}
		value, ok = m[part]
		if !ok {
			return nil
		}
	}

	return value
}

// --- Helpers ---

// defaultConfig returns the default configuration values.
func defaultConfig() map[string]any {
	return map[string]any{
		"mirror": map[string]any{
			"bmclapi":   true,
			"mcimirror": "partial",
		},
		"filter": map[string]any{
			"hashes":   true,
			"dexpub":   true,
			"mixins":   false,
			"modrinth": true,
			"mcmod":    true,
		},
		"oaf":           true,
		"showSponsorAd": true,
	}
}

// mergeConfig deep-merges src into dst. Values in src override dst.
func mergeConfig(dst, src map[string]any) map[string]any {
	result := make(map[string]any)
	for k, v := range dst {
		result[k] = v
	}
	for k, v := range src {
		if srcMap, ok := v.(map[string]any); ok {
			if dstMap, ok := result[k].(map[string]any); ok {
				result[k] = mergeConfig(dstMap, srcMap)
				continue
			}
		}
		result[k] = v
	}
	return result
}

// ConfigService explicitly exposes only the existing frontend API.
type ConfigService struct{ backend *configStore }

func NewConfigService() *ConfigService { return &ConfigService{backend: GlobalConfig} }
func (s *ConfigService) HasJava() bool {
	_, err := utils.FindJava(utils.MinJavaMajor)
	return err == nil
}
func (s *ConfigService) LoadConfig(data string) error       { return s.backend.LoadConfig(data) }
func (s *ConfigService) SaveConfig() error                  { return s.backend.SaveConfig() }
func (s *ConfigService) UpdateConfig(key string, value any) { s.backend.UpdateConfig(key, value) }
func (s *ConfigService) GetConfig() string                  { return s.backend.GetConfig() }
func (s *ConfigService) GetConfigValue(key string) any      { return s.backend.GetConfigValue(key) }
func LoadConfigFromDisk(directory string) error             { return GlobalConfig.LoadConfigFromDisk(directory) }

func configSnapshot() map[string]any {
	var snapshot map[string]any
	_ = json.Unmarshal([]byte(GlobalConfig.GetConfig()), &snapshot)
	return snapshot
}
func snapshotValue(snapshot map[string]any, key string) any {
	var value any = snapshot
	for _, part := range strings.Split(key, ".") {
		m, ok := value.(map[string]any)
		if !ok {
			return nil
		}
		value = m[part]
	}
	return value
}
func filterOptions(snapshot map[string]any) checker.Options {
	flag := func(key string, def bool) bool {
		v, ok := snapshotValue(snapshot, key).(bool)
		if ok {
			return v
		}
		return def
	}
	mirror := ""
	if value := snapshotValue(snapshot, "mirror.mcimirror"); value != nil {
		mirror = fmt.Sprint(value)
	}
	return checker.Options{Filter: checker.FilterConfig{Hashes: flag("filter.hashes", true), Dexpub: flag("filter.dexpub", true), Mixins: flag("filter.mixins", false), Modrinth: flag("filter.modrinth", true), Mcmod: flag("filter.mcmod", true), CurseForge: flag("filter.curseforge", true)}, MirrorMode: mirror}
}
func checkerOptions() checker.Options { return filterOptions(configSnapshot()) }
func installOptions() modloader.Options {
	return modloader.Options{BMCLAPI: snapshotValue(configSnapshot(), "mirror.bmclapi") == true, Progress: emitEvent}
}
func modpackOptions() modpack.Options {
	snapshot := configSnapshot()
	check := filterOptions(snapshot)
	return modpack.Options{Checker: check, Installer: modloader.Options{BMCLAPI: snapshotValue(snapshot, "mirror.bmclapi") == true}, MirrorMode: check.MirrorMode, OpenAfterFinish: snapshotValue(snapshot, "oaf") == true, Progress: emitEvent, Reveal: revealFolder}
}
