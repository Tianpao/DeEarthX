package platform

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"time"

	"dex/backend/utils"

	"resty.dev/v3"
)

// CurseForgeAPIKey is the CurseForge API key.
const CurseForgeAPIKey = "$2a$10$ydk0TLDG/Gc6uPMdz7mad.iisj2TaMDytVcIW4gcVP231VKngLBKy"

func NewCurseForge(options ...string) *CurseForge {
	urls := utils.GetMirrorUrls(mirrorMode(options))
	return &CurseForge{
		urls:   urls,
		apiKey: CurseForgeAPIKey,
		client: resty.New().
			SetBaseURL(urls.CurseForgeURL).
			SetHeader("User-Agent", "DeEarthX").
			SetHeader("x-api-key", CurseForgeAPIKey).
			SetTimeout(30*time.Second).
			SetRetryCount(2).
			AddRetryConditions(resty.RetryConditionStatusTooManyRequests, resty.RetryConditionStatus5XX).
			SetHeader("Content-Type", "application/json"),
	}
}

type CurseForge struct {
	urls   utils.MirrorUrls
	apiKey string
	client *resty.Client
}

// curseForgeManifest describes the structure of a CurseForge modpack manifest.json.
type curseForgeManifest struct {
	Minecraft struct {
		Version    string `json:"version"`
		ModLoaders []struct {
			ID string `json:"id"`
		} `json:"modLoaders"`
	} `json:"minecraft"`
	Files []struct {
		ProjectID int `json:"projectID"`
		FileID    int `json:"fileID"`
	} `json:"files"`
}

// curseForgeFileResponse describes the response from POST /v1/mods/files.
type curseForgeFileResponse struct {
	Data []struct {
		FileName    string  `json:"fileName"`
		DownloadURL *string `json:"downloadUrl"`
		FileLength  int64   `json:"fileLength"`
		Hashes      []struct {
			Value string `json:"value"`
			Algo  int    `json:"algo"`
		} `json:"hashes"`
	} `json:"data"`
}

func (cf *CurseForge) GetInfo(manifest map[string]any) (*ModpackInfo, error) {
	parsed, err := cf.Parse(manifest)
	if err != nil {
		return nil, err
	}
	return parsed.Info, nil
}

func (cf *CurseForge) Parse(manifest map[string]any) (*ParsedPack, error) {
	// Marshal back to JSON then parse into typed struct
	data, err := json.Marshal(manifest)
	if err != nil {
		return nil, fmt.Errorf("failed to re-marshal curseforge manifest: %w", err)
	}

	var cfManifest curseForgeManifest
	if err := json.Unmarshal(data, &cfManifest); err != nil {
		return nil, fmt.Errorf("failed to parse curseforge manifest: %w", err)
	}

	result := &ModpackInfo{
		Minecraft: cfManifest.Minecraft.Version,
	}

	if len(cfManifest.Minecraft.ModLoaders) > 0 {
		id := cfManifest.Minecraft.ModLoaders[0].ID
		if loader, version, ok := parseLoaderID(id); ok {
			result.Loader = loader
			result.LoaderVersion = version
		}
	}

	return &ParsedPack{Info: result, Download: func(path string, progress func(int, int, string)) error {
		return cf.downloadManifest(cfManifest, path, progress)
	}}, nil
}

func (cf *CurseForge) DownloadFile(manifest map[string]any, path string, progressFn func(total, completed int, name string)) error {
	parsed, err := cf.Parse(manifest)
	if err != nil {
		return err
	}
	return parsed.Download(path, progressFn)
}

func (cf *CurseForge) downloadManifest(cfManifest curseForgeManifest, path string, progressFn func(int, int, string)) error {

	if len(cfManifest.Files) == 0 {
		return nil
	}

	// Collect file IDs
	fileIDs := make([]int, len(cfManifest.Files))
	for i, f := range cfManifest.Files {
		fileIDs[i] = f.FileID
	}

	// POST to CurseForge API to get file download metadata
	resp, err := cf.client.R().
		SetRetryAllowNonIdempotent(true). // This POST only reads file metadata.
		SetBody(map[string]any{"fileIds": fileIDs}).
		Post("v1/mods/files")
	if err != nil {
		return fmt.Errorf("failed to fetch curseforge file info: %w", err)
	}
	if resp.StatusCode() >= 400 {
		return fmt.Errorf("curseforge API returned HTTP %d: %s", resp.StatusCode(), string(resp.Bytes()))
	}

	var fileResp curseForgeFileResponse
	if err := json.Unmarshal(resp.Bytes(), &fileResp); err != nil {
		return fmt.Errorf("failed to parse curseforge file response: %w", err)
	}

	// Build download list
	var downloadItems []utils.DownloadOption
	for _, e := range fileResp.Data {
		// Skip .zip files and entries with null download URLs
		if strings.HasSuffix(e.FileName, ".zip") || e.DownloadURL == nil || *e.DownloadURL == "" {
			continue
		}

		unpath := filepath.Join(path, "mods", e.FileName)
		// Replace official CDN domain with mirror URL
		url := strings.Replace(*e.DownloadURL, "https://edge.forgecdn.net", cf.urls.CurseForgeDurl, 1)
		hash := ""
		for _, h := range e.Hashes {
			if h.Algo == 1 {
				hash = h.Value
				break
			}
		}

		downloadItems = append(downloadItems, utils.DownloadOption{
			URL:          url,
			FileSize:     e.FileLength,
			ExpectedHash: hash,
			FilePath:     unpath,
			UseChunked:   true,
		})
	}

	if len(downloadItems) == 0 {
		slog.Info("CurseForge: no downloadable files found")
		return nil
	}

	// Use WFastDownload with progress reporting and chunked downloads enabled
	return utils.WFastDownload(downloadItems, progressFn)
}
