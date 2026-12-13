package wails

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestConfigurationDefaultsAndSnapshot(t *testing.T) {
	store := newConfigStore()
	dir := t.TempDir()
	if err := store.LoadConfigFromDisk(dir); err != nil {
		t.Fatal(err)
	}
	var data map[string]any
	if err := json.Unmarshal([]byte(store.GetConfig()), &data); err != nil {
		t.Fatal(err)
	}
	options := filterOptions(data)
	if !options.Filter.Hashes || !options.Filter.Dexpub || !options.Filter.Modrinth || !options.Filter.Mcmod || !options.Filter.CurseForge || options.Filter.Mixins || options.MirrorMode != "partial" {
		t.Fatalf("defaults: %+v", options)
	}
	if _, exists := data["filter"].(map[string]any)["curseforge"]; exists {
		t.Fatal("added persisted default key")
	}
	empty := filterOptions(map[string]any{})
	if empty.MirrorMode != "" || !empty.Filter.CurseForge {
		t.Fatalf("missing values: %+v", empty)
	}
	store.UpdateConfig("filter.hashes", false)
	if !options.Filter.Hashes {
		t.Fatal("snapshot changed")
	}
	if err := store.SaveConfig(); err != nil {
		t.Fatal(err)
	}
	loaded := newConfigStore()
	if err := loaded.LoadConfigFromDisk(dir); err != nil {
		t.Fatal(err)
	}
	if loaded.GetConfigValue("filter.hashes") != false {
		t.Fatal("configuration did not persist")
	}
	if _, err := os.Stat(filepath.Join(dir, "config.json")); err != nil {
		t.Fatal(err)
	}
}
