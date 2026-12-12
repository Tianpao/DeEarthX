package download

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"dex/backend/platform"
)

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

// ZipInfo contains parsed information from a modpack ZIP.
type ZipInfo struct {
	ManifestType string         // "manifest.json", "modrinth.index.json" or "mmc-pack.json"
	ManifestData map[string]any // parsed manifest content
	FileCount    int            // total entries in the ZIP
	archiveRoot  string         // instance directory prefix for MultiMC exports
}

// UnzipProgress represents progress during ZIP extraction.
type UnzipProgress struct {
	FileName string
	Total    int
	Current  int
}

// isBlacklistedEntry checks if a ZIP entry path should be skipped during extraction.
func isBlacklistedEntry(filename string) bool {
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

// ExtractMrpackFromZip extracts a nested modpack.mrpack from a PCL-style ZIP.
// If the ZIP does not contain modpack.mrpack, returns the original buffer unchanged.
func ExtractMrpackFromZip(buffer []byte, filename ...string) ([]byte, error) {
	if len(filename) > 0 && !strings.HasSuffix(filename[0], ".zip") {
		return buffer, nil
	}

	reader, err := zip.NewReader(bytes.NewReader(buffer), int64(len(buffer)))
	if err != nil {
		return buffer, nil // not a valid zip, return original
	}

	for _, f := range reader.File {
		if f.Name == "modpack.mrpack" {
			rc, err := f.Open()
			if err != nil {
				return nil, fmt.Errorf("failed to open modpack.mrpack: %w", err)
			}
			defer rc.Close()

			data, err := io.ReadAll(rc)
			if err != nil {
				return nil, fmt.Errorf("failed to read modpack.mrpack: %w", err)
			}
			return data, nil
		}
	}

	// No modpack.mrpack found, return original buffer
	return buffer, nil
}

// PreviewPlatform inspects directory entries and only reads manifest.json when
// needed to distinguish older MCBBS exports from CurseForge packs.
func PreviewPlatform(reader *zip.Reader) string {
	var manifest *zip.File
	for _, f := range reader.File {
		switch f.Name {
		case "modpack.mrpack":
			return "modrinth"
		case "mcbbs.packmeta":
			// HMCL may also include a compatibility CurseForge manifest.
			return "mcbbs"
		case "manifest.json", "modrinth.index.json", "mmc-pack.json":
			if manifest == nil {
				manifest = f
			}
		}
	}
	if manifest == nil {
		manifest, _ = wrappedMultiMCManifest(reader)
	}
	if manifest == nil {
		return ""
	}
	if manifest.Name == "manifest.json" {
		r, err := manifest.Open()
		if err != nil {
			return ""
		}
		defer r.Close()
		var header struct {
			Addons    json.RawMessage `json:"addons"`
			Minecraft json.RawMessage `json:"minecraft"`
		}
		if json.NewDecoder(io.LimitReader(r, 4<<20)).Decode(&header) != nil {
			return ""
		}
		if header.Addons != nil {
			return "mcbbs"
		}
		if header.Minecraft == nil {
			return ""
		}
	}
	return platform.WhatPlatform(path.Base(manifest.Name))
}

// ProcessZipEntries scans a ZIP buffer for supported modpack manifests
// and returns parsed information about the modpack.
func ProcessZipEntries(buffer []byte) (*ZipInfo, error) {
	if len(buffer) == 0 {
		return nil, fmt.Errorf("zip data is empty")
	}

	reader, err := zip.NewReader(bytes.NewReader(buffer), int64(len(buffer)))
	if err != nil {
		return nil, fmt.Errorf("failed to open zip: %w", err)
	}

	importantFiles := []string{"manifest.json", "modrinth.index.json", "mmc-pack.json"}

	for _, f := range reader.File {
		for _, important := range importantFiles {
			if f.Name == important {
				rc, err := f.Open()
				if err != nil {
					continue
				}

				data, err := io.ReadAll(rc)
				rc.Close()
				if err != nil {
					continue
				}

				var manifest map[string]any
				if err := json.Unmarshal(data, &manifest); err != nil {
					continue
				}

				return &ZipInfo{
					ManifestType: important,
					ManifestData: manifest,
					FileCount:    len(reader.File),
				}, nil
			}
		}
	}

	candidate, err := wrappedMultiMCManifest(reader)
	if err != nil {
		return nil, err
	}
	if candidate != nil {
		rc, err := candidate.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		data, err := io.ReadAll(rc)
		if err != nil {
			return nil, fmt.Errorf("failed to read MultiMC manifest: %w", err)
		}
		var manifest map[string]any
		if err := json.Unmarshal(data, &manifest); err != nil {
			return nil, fmt.Errorf("invalid MultiMC manifest: %w", err)
		}
		return &ZipInfo{ManifestType: "mmc-pack.json", ManifestData: manifest, FileCount: len(reader.File), archiveRoot: path.Dir(candidate.Name) + "/"}, nil
	}
	return nil, fmt.Errorf("no manifest file found in modpack (expected manifest.json, modrinth.index.json or mmc-pack.json)")
}

// Some launchers wrap the exported instance in a single top-level directory.
func wrappedMultiMCManifest(reader *zip.Reader) (*zip.File, error) {
	var candidate *zip.File
	for _, f := range reader.File {
		parts := strings.Split(f.Name, "/")
		if len(parts) == 2 && parts[1] == "mmc-pack.json" && parts[0] != "" && parts[0] != "." && parts[0] != ".." && !strings.ContainsAny(parts[0], `\:`) {
			if candidate != nil {
				return nil, fmt.Errorf("multiple MultiMC instances in archive")
			}
			candidate = f
		}
	}
	return candidate, nil
}

// UnzipOverrides extracts overrides/ (or the MultiMC game directory) into the instance directory.
// Files matching the blacklist are skipped. Existing files are not overwritten.
func UnzipOverrides(zipData []byte, instanceName string, appDir string, progressFn func(UnzipProgress)) error {
	reader, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		return fmt.Errorf("failed to open zip: %w", err)
	}

	instancePath := filepath.Join(appDir, "instance", instanceName)
	total := len(reader.File)
	prefix := "overrides/"
	if info, err := ProcessZipEntries(zipData); err == nil && info.ManifestType == "mmc-pack.json" {
		prefix = ""
		for _, dir := range []string{".minecraft/", "minecraft/"} {
			candidate := info.archiveRoot + dir
			for _, f := range reader.File {
				if strings.HasPrefix(f.Name, candidate) {
					if prefix != "" && prefix != candidate {
						return fmt.Errorf("ambiguous MultiMC game directories")
					}
					prefix = candidate
					break
				}
			}
		}
		if prefix == "" {
			return fmt.Errorf("MultiMC archive has no .minecraft/ or minecraft/ directory")
		}
	}

	for idx, f := range reader.File {
		if progressFn != nil {
			progressFn(UnzipProgress{
				FileName: f.Name,
				Total:    total,
				Current:  idx + 1,
			})
		}

		// Only extract entries in the selected game/overrides directory.
		if !strings.HasPrefix(f.Name, prefix) {
			continue
		}

		// Skip the source directory itself.
		if f.Name == prefix {
			continue
		}

		targetPath := strings.TrimPrefix(f.Name, prefix)
		// Reject traversal and Windows path syntax before touching the filesystem.
		if strings.ContainsAny(targetPath, `\:`) || strings.HasPrefix(targetPath, "/") || path.Clean(targetPath) == ".." || strings.HasPrefix(path.Clean(targetPath), "../") {
			return fmt.Errorf("unsafe zip entry: %s", f.Name)
		}
		targetPath = path.Clean(targetPath)
		// Apply the same client-file blacklist to all supported archive layouts.
		if isBlacklistedEntry("overrides/" + targetPath) {
			continue
		}

		if f.FileInfo().IsDir() {
			dirPath := filepath.Join(instancePath, targetPath)
			if err := os.MkdirAll(dirPath, 0o755); err != nil {
				return err
			}
			continue
		}

		// Ensure parent directory exists
		fullPath := filepath.Join(instancePath, targetPath)
		dirPath := filepath.Dir(fullPath)
		if err := os.MkdirAll(dirPath, 0o755); err != nil {
			return err
		}

		// Skip if file already exists
		if _, err := os.Stat(fullPath); err == nil {
			continue
		}

		rc, err := f.Open()
		if err != nil {
			return fmt.Errorf("failed to open zip entry %s: %w", f.Name, err)
		}

		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return fmt.Errorf("failed to read zip entry %s: %w", f.Name, err)
		}

		if err := os.WriteFile(fullPath, data, 0o644); err != nil {
			return fmt.Errorf("failed to write file %s: %w", fullPath, err)
		}
	}

	return nil
}
