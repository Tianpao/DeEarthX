package platform

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"

	checkerutils "dex/backend/checker/utils"

	"resty.dev/v3"
)

// DexpubFilter checks mods against the Galaxy Square API.
type DexpubFilter struct {
	client   *resty.Client
	mu       sync.Mutex
	cached   *DexpubCheckResult
	cacheKey string
}

func NewDexpubFilter() *DexpubFilter {
	return &DexpubFilter{
		client: resty.New().
			SetBaseURL(galaxyBaseURL).
			SetHeader("User-Agent", "DeEarthX"),
	}
}

const galaxyBaseURL = "https://galaxy.tianpao.top/"

// Galaxy provides submission operations alongside the Galaxy filtering strategy.
type Galaxy struct{ client *resty.Client }

func NewGalaxy() *Galaxy {
	return &Galaxy{client: resty.New().SetBaseURL(galaxyBaseURL).SetHeader("User-Agent", "DeEarthX")}
}

func (g *Galaxy) ExtractModIDs(paths []string) []string {
	seen := map[string]bool{}
	var result []string
	for _, path := range paths {
		for _, id := range checkerutils.ExtractModIDs(path) {
			if !seen[id] {
				seen[id] = true
				result = append(result, id)
			}
		}
	}
	return result
}

func (g *Galaxy) SubmitModIDs(modType string, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	resp, err := g.client.R().SetBody(map[string]any{"modid": ids}).Post("mod/submit/" + modType)
	if err != nil {
		return err
	}
	if resp.StatusCode() >= 400 {
		return fmt.Errorf("galaxy submit failed (status %d): %s", resp.StatusCode(), resp.String())
	}
	return nil
}

func (df *DexpubFilter) Name() string { return "DexpubFilter" }

func (df *DexpubFilter) Filter(files []checkerutils.FileInfo) ([]string, error) {
	result, err := df.checkDexpub(files)
	if err != nil {
		return nil, err
	}
	return result.ClientMods, nil
}

// GetServerMods returns the server-side mods identified by Dexpub.
func (df *DexpubFilter) GetServerMods(files []checkerutils.FileInfo) ([]string, error) {
	result, err := df.checkDexpub(files)
	if err != nil {
		return nil, err
	}
	return result.ServerMods, nil
}

func (df *DexpubFilter) checkDexpub(files []checkerutils.FileInfo) (*DexpubCheckResult, error) {
	cacheKey := ""
	for _, f := range files {
		cacheKey += f.Filename + ","
	}

	df.mu.Lock()
	if df.cached != nil && df.cacheKey == cacheKey {
		result := df.cached
		df.mu.Unlock()
		return result, nil
	}
	df.mu.Unlock()

	clientMods := []string{}
	serverMods := []string{}
	modIDs := []string{}
	modIDToFilename := make(map[string]string)

	for _, file := range files {
		for _, id := range checkerutils.ExtractGalaxyCheckIDs(file.Infos) {
			modIDs = append(modIDs, id)
			modIDToFilename[id] = file.Filename
		}
	}

	if len(modIDs) == 0 {
		result := &DexpubCheckResult{ServerMods: serverMods, ClientMods: clientMods}
		df.mu.Lock()
		df.cached = result
		df.cacheKey = cacheKey
		df.mu.Unlock()
		return result, nil
	}

	resp, err := df.client.R().
		SetBody(map[string]any{"modids": modIDs}).
		Post("mod/check")
	if err != nil {
		slog.Error("Dexpub API error", "error", err)
		return &DexpubCheckResult{ServerMods: serverMods, ClientMods: clientMods}, nil
	}

	var modIDToIsClient map[string]bool
	if err := json.Unmarshal(resp.Bytes(), &modIDToIsClient); err != nil {
		slog.Error("Dexpub API response parse error", "error", err)
		return &DexpubCheckResult{ServerMods: serverMods, ClientMods: clientMods}, nil
	}

	for modID, isClient := range modIDToIsClient {
		filename, ok := modIDToFilename[modID]
		if !ok {
			continue
		}
		if isClient {
			clientMods = append(clientMods, filename)
		} else {
			serverMods = append(serverMods, filename)
		}
	}

	result := &DexpubCheckResult{ServerMods: serverMods, ClientMods: clientMods}
	df.mu.Lock()
	df.cached = result
	df.cacheKey = cacheKey
	df.mu.Unlock()
	return result, nil
}

// DexpubCheckResult contains the result of a Galaxy Square (Dexpub) check.
type DexpubCheckResult struct {
	ServerMods []string `json:"serverMods"`
	ClientMods []string `json:"clientMods"`
}
