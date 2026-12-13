package platform

import (
	"encoding/json"
	"log/slog"
	"net/url"

	checkerutils "dex/backend/checker/utils"
	"dex/backend/utils"

	"resty.dev/v3"
)

// HashFilter checks mods by querying Modrinth's version_files API with SHA1 hashes.
type HashFilter struct {
	urls   utils.MirrorUrls
	client *resty.Client
}

func NewHashFilter(options ...string) *HashFilter {
	return &HashFilter{
		urls:   utils.GetMirrorUrls(mirrorMode(options)),
		client: resty.New().SetHeader("User-Agent", "DeEarth"),
	}
}

func (hf *HashFilter) Name() string { return "HashFilter" }

func (hf *HashFilter) Filter(files []checkerutils.FileInfo) ([]string, error) {
	verdicts := hf.Verdicts(files)
	var clientMods []string
	for f, v := range verdicts {
		if v == checkerutils.VerdictClient {
			clientMods = append(clientMods, f)
		}
	}
	return clientMods, nil
}

// Verdicts returns, per file, how Modrinth (resolved by SHA1) classifies it:
// VerdictClient for client-only, VerdictServer for known dual/server-capable,
// or absent (VerdictUnknown) when Modrinth has no data on the file.
func (hf *HashFilter) Verdicts(files []checkerutils.FileInfo) map[string]checkerutils.SideVerdict {
	result := make(map[string]checkerutils.SideVerdict)
	if len(files) == 0 {
		return result
	}

	hashToFilename := make(map[string]string)
	hashes := make([]string, len(files))
	for i, file := range files {
		hashToFilename[file.Hash] = file.Filename
		hashes[i] = file.Hash
	}

	resp, err := hf.client.R().
		SetHeader("Content-Type", "application/json").
		SetBody(map[string]any{"hashes": hashes, "algorithm": "sha1"}).
		Post(hf.urls.ModrinthURL + "/v2/version_files")
	if err != nil {
		slog.Error("Hash filter: Modrinth version_files API error", "error", err)
		return result
	}

	var hashResponse map[string]struct {
		ProjectID string `json:"project_id"`
	}
	if err := json.Unmarshal(resp.Bytes(), &hashResponse); err != nil {
		slog.Error("Hash filter: failed to parse response", "error", err)
		return result
	}

	projectIDToFilename := make(map[string]string)
	projectIDs := make([]string, 0)
	for hash, info := range hashResponse {
		if filename, ok := hashToFilename[hash]; ok {
			projectIDToFilename[info.ProjectID] = filename
			projectIDs = append(projectIDs, info.ProjectID)
		}
	}

	if len(projectIDs) == 0 {
		return result
	}

	projects, err := queryModrinthProjects(hf.client, hf.urls.ModrinthURL, projectIDs, false)
	if err != nil {
		slog.Error("Hash filter: Modrinth projects API error", "error", err)
		return result
	}

	for _, p := range projects {
		filename, ok := projectIDToFilename[p.ID]
		if !ok {
			continue
		}
		if p.ClientSide == "required" && p.ServerSide == "unsupported" {
			result[filename] = checkerutils.VerdictClient
		} else {
			result[filename] = checkerutils.VerdictServer
		}
	}

	return result
}

// ModrinthFilter checks mods by reading embedded modrinth.json project IDs.
type ModrinthFilter struct {
	urls   utils.MirrorUrls
	client *resty.Client
}

func NewModrinthFilter(options ...string) *ModrinthFilter {
	return &ModrinthFilter{
		urls:   utils.GetMirrorUrls(mirrorMode(options)),
		client: resty.New().SetHeader("User-Agent", "DeEarth"),
	}
}

func (mf *ModrinthFilter) Name() string { return "ModrinthFilter" }

func (mf *ModrinthFilter) Filter(files []checkerutils.FileInfo) ([]string, error) {
	verdicts := mf.Verdicts(files)
	var clientMods []string
	for f, v := range verdicts {
		if v == checkerutils.VerdictClient {
			clientMods = append(clientMods, f)
		}
	}
	return clientMods, nil
}

// Verdicts returns, per file, how Modrinth (resolved by embedded project IDs)
// classifies it: VerdictClient for client-only, VerdictServer for known
// dual/server-capable, or absent when the mod has no embedded Modrinth ID or
// the project is unknown.
func (mf *ModrinthFilter) Verdicts(files []checkerutils.FileInfo) map[string]checkerutils.SideVerdict {
	result := make(map[string]checkerutils.SideVerdict)

	type fileProject struct {
		filename  string
		projectID string
	}

	var fileProjects []fileProject
	for _, file := range files {
		projectID := mf.extractProjectID(file.Infos)
		if projectID != "" {
			fileProjects = append(fileProjects, fileProject{filename: file.Filename, projectID: projectID})
		}
	}

	if len(fileProjects) == 0 {
		return result
	}

	seen := make(map[string]bool)
	var uniqueIDs []string
	for _, fp := range fileProjects {
		if !seen[fp.projectID] {
			seen[fp.projectID] = true
			uniqueIDs = append(uniqueIDs, fp.projectID)
		}
	}

	projectMap := mf.fetchProjectInfo(uniqueIDs)

	for _, fp := range fileProjects {
		project, ok := projectMap[fp.projectID]
		if !ok {
			continue // unknown
		}
		if isClientMod(project) {
			result[fp.filename] = checkerutils.VerdictClient
		} else {
			result[fp.filename] = checkerutils.VerdictServer
		}
	}

	return result
}

func (mf *ModrinthFilter) extractProjectID(infos []checkerutils.InfoFile) string {
	for _, info := range infos {
		if info.Name == "modrinth.index.json" || info.Name == "modrinth.json" {
			var data struct {
				ProjectID string `json:"project_id"`
			}
			if err := json.Unmarshal([]byte(info.Data), &data); err == nil && data.ProjectID != "" {
				return data.ProjectID
			}
		}
	}
	return ""
}

type modrinthProject struct {
	ID          string   `json:"id"`
	ClientSide  string   `json:"client_side"`
	ServerSide  string   `json:"server_side"`
	ProjectType string   `json:"project_type"`
	Categories  []string `json:"categories"`
}

func (mf *ModrinthFilter) fetchProjectInfo(projectIDs []string) map[string]modrinthProject {
	result := make(map[string]modrinthProject)
	batchSize := 50

	for i := 0; i < len(projectIDs); i += batchSize {
		end := i + batchSize
		if end > len(projectIDs) {
			end = len(projectIDs)
		}
		batch := projectIDs[i:end]

		projects, err := queryModrinthProjects(mf.client, mf.urls.ModrinthURL, batch, true)
		if err != nil {
			slog.Error("Modrinth filter: batch query error", "error", err)
			continue
		}

		for _, p := range projects {
			result[p.ID] = p
		}
	}

	return result
}

// Both identification paths share transport/decoding, not verdict policy.
// Keep the historical GET versus POST and batching behavior unchanged.
func queryModrinthProjects(client *resty.Client, baseURL string, ids []string, post bool) ([]modrinthProject, error) {
	data, _ := json.Marshal(ids)
	endpoint := baseURL + "/v2/projects?" + (url.Values{"ids": {string(data)}}).Encode()
	request := client.R()
	var response *resty.Response
	var err error
	if post {
		response, err = request.SetHeader("Content-Type", "application/json").Post(endpoint)
	} else {
		response, err = request.Get(endpoint)
	}
	if err != nil {
		return nil, err
	}
	var projects []modrinthProject
	err = json.Unmarshal(response.Bytes(), &projects)
	return projects, err
}

func isClientMod(project modrinthProject) bool {
	return project.ClientSide == "required" ||
		(project.ClientSide == "optional" && project.ServerSide == "unsupported")
}

func mirrorMode(options []string) string {
	if len(options) > 0 {
		return options[0]
	}
	return ""
}
