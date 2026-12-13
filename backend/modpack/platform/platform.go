package platform

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// XPlatform is the interface that all platform implementations must fulfill.
type XPlatform interface {
	GetInfo(manifest map[string]any) (*ModpackInfo, error)
	DownloadFile(manifest map[string]any, path string, progressFn func(total, completed int, name string)) error
}

// ParsedPack holds a single typed manifest parse. Download remains lazy so
// previews and metadata inspection never resolve remote files or write output.
type ParsedPack struct {
	Info     *ModpackInfo
	Download func(string, func(int, int, string)) error
}

func ParsePack(platform XPlatform, manifest map[string]any) (*ParsedPack, error) {
	if parser, ok := platform.(interface {
		Parse(map[string]any) (*ParsedPack, error)
	}); ok {
		return parser.Parse(manifest)
	}
	info, err := platform.GetInfo(manifest)
	if err != nil {
		return nil, err
	}
	return &ParsedPack{Info: info, Download: func(path string, progress func(int, int, string)) error {
		return platform.DownloadFile(manifest, path, progress)
	}}, nil
}

// ModpackInfo contains the parsed modpack information.
type ModpackInfo struct {
	Minecraft     string `json:"minecraft"`
	Loader        string `json:"loader"`
	LoaderVersion string `json:"loader_version"`
}

// NewPlatform returns an XPlatform implementation based on the platform name.
func NewPlatform(plat string, options ...string) XPlatform {
	switch plat {
	case "curseforge":
		return NewCurseForge(options...)
	case "modrinth":
		return NewModrinth(options...)
	case "multimc":
		return &MultiMC{}
	default:
		return nil
	}
}

// WhatPlatform determines the platform from a manifest filename.
func WhatPlatform(filename string) string {
	switch filename {
	case "manifest.json":
		return "curseforge"
	case "modrinth.index.json":
		return "modrinth"
	case "mmc-pack.json":
		return "multimc"
	default:
		return ""
	}
}

// ParseManifest is a helper to parse raw JSON bytes into a map.
func ParseManifest(data []byte) (map[string]any, error) {
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to parse manifest: %w", err)
	}
	return result, nil
}

// loaderIDRe matches loader IDs like "forge-47.3.0" or "neoforge-21.1.1".
var loaderIDRe = regexp.MustCompile(`^([^-]+)-(.*)$`)

// parseLoaderID splits a loader ID string like "forge-47.3.0" into ("forge", "47.3.0").
func parseLoaderID(id string) (loader, version string, ok bool) {
	m := loaderIDRe.FindStringSubmatch(id)
	if len(m) < 3 {
		return "", "", false
	}
	return m[1], m[2], true
}

// getStringFromMap safely extracts a string value from a nested map.
func getStringFromMap(m map[string]any, keys ...string) string {
	var current any = m
	for _, key := range keys {
		switch v := current.(type) {
		case map[string]any:
			current = v[key]
		default:
			return ""
		}
	}
	if s, ok := current.(string); ok {
		return s
	}
	return ""
}

func mirrorMode(options []string) string {
	if len(options) > 0 {
		return options[0]
	}
	return ""
}

// Blacklisted paths that are skipped during overrides extraction.
var blacklistedPaths = []string{
	"overrides/options.txt",
	"overrides/shaderpacks",
	"overrides/essential",
	"overrides/resourcepacks",
	"overrides/PCL",
	"overrides/CustomSkinLoader",
	"overrides/servers.dat",
}

// IsBlacklistedEntry checks if a ZIP entry path should be skipped during extraction.
func IsBlacklistedEntry(filename string) bool {
	if filename == "overrides/" || filename == "overrides" {
		return true
	}

	for _, item := range blacklistedPaths {
		normalizedItem := item
		if !strings.HasSuffix(normalizedItem, "/") {
			normalizedItem += "/"
		}
		normalizedFilename := filename
		if !strings.HasSuffix(normalizedFilename, "/") {
			normalizedFilename += "/"
		}
		if normalizedFilename == normalizedItem || strings.HasPrefix(normalizedFilename, normalizedItem) {
			return true
		}
	}
	return false
}

// UnzipProgress represents progress during ZIP extraction.
type UnzipProgress struct {
	FileName string
	Total    int
	Current  int
}
