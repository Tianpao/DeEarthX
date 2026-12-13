package platform

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"dex/backend/utils"
)

func NewModrinth(options ...string) *Modrinth {
	return &Modrinth{
		urls: utils.GetMirrorUrls(mirrorMode(options)),
	}
}

type Modrinth struct {
	urls utils.MirrorUrls
}

// modrinthManifest describes the structure of a Modrinth modrinth.index.json.
type modrinthManifest struct {
	Files []struct {
		Path      string            `json:"path"`
		Downloads []string          `json:"downloads"`
		FileSize  int               `json:"fileSize"`
		Hashes    map[string]string `json:"hashes"`
	} `json:"files"`
	Dependencies map[string]string `json:"dependencies"`
}

func (m *Modrinth) GetInfo(manifest map[string]any) (*ModpackInfo, error) {
	parsed, err := m.Parse(manifest)
	if err != nil {
		return nil, err
	}
	return parsed.Info, nil
}

func (m *Modrinth) Parse(manifest map[string]any) (*ParsedPack, error) {
	// Marshal back to JSON then parse into typed struct
	data, err := json.Marshal(manifest)
	if err != nil {
		return nil, fmt.Errorf("failed to re-marshal modrinth manifest: %w", err)
	}

	var mrManifest modrinthManifest
	if err := json.Unmarshal(data, &mrManifest); err != nil {
		return nil, fmt.Errorf("failed to parse modrinth manifest: %w", err)
	}

	result := &ModpackInfo{
		Minecraft: mrManifest.Dependencies["minecraft"],
	}

	// Find the mod loader from dependencies
	loaders := []string{"forge", "neoforge", "fabric-loader"}
	for _, key := range loaders {
		if _, ok := mrManifest.Dependencies[key]; ok {
			result.Loader = key
			result.LoaderVersion = mrManifest.Dependencies[key]
			break
		}
	}

	return &ParsedPack{Info: result, Download: func(path string, progress func(int, int, string)) error {
		return m.downloadManifest(mrManifest, path, progress)
	}}, nil
}

func (m *Modrinth) DownloadFile(manifest map[string]any, path string, progressFn func(total, completed int, name string)) error {
	parsed, err := m.Parse(manifest)
	if err != nil {
		return err
	}
	return parsed.Download(path, progressFn)
}

func (m *Modrinth) downloadManifest(mrManifest modrinthManifest, path string, progressFn func(int, int, string)) error {

	// Build download list
	var downloadItems []utils.DownloadOption
	for _, e := range mrManifest.Files {
		// Skip .zip files
		if strings.HasSuffix(e.Path, ".zip") {
			continue
		}

		if len(e.Downloads) == 0 {
			continue
		}

		// Replace official CDN domain with mirror URL
		url := strings.Replace(e.Downloads[0], "https://cdn.modrinth.com", m.urls.ModrinthDurl, 1)
		unpath := filepath.Join(path, e.Path)

		downloadItems = append(downloadItems, utils.DownloadOption{
			URL:          url,
			FileSize:     int64(e.FileSize),
			ExpectedHash: e.Hashes["sha1"],
			FilePath:     unpath,
			UseChunked:   true,
		})
	}

	if len(downloadItems) == 0 {
		return nil
	}

	// Use WFastDownload with progress reporting and chunked downloads enabled
	return utils.WFastDownload(downloadItems, progressFn)
}
