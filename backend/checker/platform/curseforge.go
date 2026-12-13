package platform

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	checkerutils "dex/backend/checker/utils"
	"dex/backend/utils"

	"resty.dev/v3"
)

// CurseForgeFilter reads side tags from the exact fingerprint-matched file.
// Matched files without side tags are treated as server/retained by policy.
type CurseForgeFilter struct {
	// fingerprints optionally holds a fingerprint map resolved once by the runner
	// and shared with the Mcmod filter, so the slow API is hit only once.
	fingerprints map[uint32]FingerprintMatch
}

func NewCurseForgeFilter() *CurseForgeFilter {
	return &CurseForgeFilter{}
}

func (cf *CurseForgeFilter) Name() string { return "CurseForgeFilter" }

// SetSharedFingerprints supplies a pre-resolved fingerprint map so the filter
// skips the network call. The map must cover a superset of the files passed to Filter.
func (cf *CurseForgeFilter) SetSharedFingerprints(m map[uint32]FingerprintMatch) {
	cf.fingerprints = m
}

func (cf *CurseForgeFilter) Filter(files []checkerutils.FileInfo) ([]string, error) {
	verdicts := cf.Verdicts(files)
	var clientMods []string
	for f, v := range verdicts {
		if v == checkerutils.VerdictClient {
			clientMods = append(clientMods, f)
		}
	}
	return clientMods, nil
}

// Verdicts returns, per file, how CurseForge (by fingerprint) classifies it:
// VerdictClient for a Client-only tag, VerdictServer otherwise for matched files.
// Unmatched files stay unknown. Server means retain by policy, not verified safety.
func (cf *CurseForgeFilter) Verdicts(files []checkerutils.FileInfo) map[string]checkerutils.SideVerdict {
	result := make(map[string]checkerutils.SideVerdict)

	var fingerprints []uint32
	for _, file := range files {
		if file.Murmur2 != 0 {
			fingerprints = append(fingerprints, file.Murmur2)
		}
	}

	if len(fingerprints) == 0 {
		return result
	}

	matches := cf.fingerprints
	if matches == nil {
		slog.Info("CurseForgeFilter: resolving fingerprints")
		matches = ResolveFingerprints(fingerprints)
	}

	for _, file := range files {
		match, ok := matches[file.Murmur2]
		if !ok {
			continue
		}
		if verdict := curseForgeSideVerdict(match.GameVersions); verdict != checkerutils.VerdictUnknown {
			result[file.Filename] = verdict
		}
	}

	return result
}

// hasClientOnly reports whether the gameVersions list marks a mod as client-only,
// i.e. it includes "Client" but not "Server".
func hasClientOnly(gameVersions []string) bool {
	return curseForgeSideVerdict(gameVersions) == checkerutils.VerdictClient
}

func curseForgeSideVerdict(gameVersions []string) checkerutils.SideVerdict {
	var hasClient, hasServer bool
	for _, v := range gameVersions {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "client":
			hasClient = true
		case "server":
			hasServer = true
		}
	}
	if hasServer {
		return checkerutils.VerdictServer
	}
	if hasClient {
		return checkerutils.VerdictClient
	}
	return checkerutils.VerdictServer
}

// curseForgeGameID is the CurseForge Minecraft game ID used by the fingerprints API.
const curseForgeGameID = 432

// fingerprintBatchSize caps the fingerprints sent per request. The CurseForge
// fingerprints endpoint is slow to process large batches server-side, so keeping
// requests small keeps them inside the timeout.
const fingerprintBatchSize = 100

// fingerprintRetries is how many times a failed batch is retried before giving up.
const fingerprintRetries = 3

// FingerprintMatch is the subset of the CurseForge fingerprints response we use.
type FingerprintMatch struct {
	ModID        int
	FileID       int
	GameVersions []string
}

// ResolveFingerprints resolves CurseForge fingerprints in small concurrent batches
// and returns a map from file fingerprint to match. It is the single entry point
// shared by the CurseForge and Mcmod filters so the slow API is hit only once.
func ResolveFingerprints(fingerprints []uint32, options ...string) map[uint32]FingerprintMatch {
	result := make(map[uint32]FingerprintMatch)
	if len(fingerprints) == 0 {
		return result
	}
	// A fingerprint may belong to several identical local files; query it once.
	seen := make(map[uint32]bool, len(fingerprints))
	unique := make([]uint32, 0, len(fingerprints))
	for _, fp := range fingerprints {
		if fp != 0 && !seen[fp] {
			seen[fp] = true
			unique = append(unique, fp)
		}
	}
	fingerprints = unique

	urls := utils.GetMirrorUrls(mirrorMode(options))
	client := newFingerprintClient()
	defer client.Close()

	var mu sync.Mutex
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup

	for len(fingerprints) > 0 {
		n := fingerprintBatchSize
		if len(fingerprints) < n {
			n = len(fingerprints)
		}
		batch := fingerprints[:n]
		fingerprints = fingerprints[n:]

		wg.Add(1)
		sem <- struct{}{}
		go func(batch []uint32) {
			defer wg.Done()
			defer func() { <-sem }()
			for fp, match := range queryFingerprintBatch(client, urls.CurseForgeURL, batch) {
				mu.Lock()
				result[fp] = match
				mu.Unlock()
			}
		}(batch)
	}
	wg.Wait()
	return result
}

// newFingerprintClient builds the shared CurseForge API client. The timeout is
// generous because the fingerprints endpoint is slow under load.
func newFingerprintClient() *resty.Client {
	return resty.New().
		SetHeader("User-Agent", "DeEarthX").
		SetHeader("x-api-key", curseForgeAPIKey).
		SetHeader("Content-Type", "application/json").
		SetHeader("Accept", "application/json").
		SetTimeout(60 * time.Second)
}

// queryFingerprintBatch posts one batch of fingerprints and returns the matches,
// retrying transient failures a few times.
func queryFingerprintBatch(client *resty.Client, baseURL string, batch []uint32) map[uint32]FingerprintMatch {
	for attempt := 0; attempt < fingerprintRetries; attempt++ {
		resp, err := client.R().
			SetBody(map[string]any{"fingerprints": batch}).
			Post(baseURL + "/v1/fingerprints/" + fmt.Sprintf("%d", curseForgeGameID))
		if err == nil && resp.StatusCode() >= 200 && resp.StatusCode() < 300 {
			matches, parseErr := parseFingerprintMatches(resp.Bytes(), batch)
			if parseErr != nil {
				slog.Warn("CurseForge fingerprints: failed to parse response", "error", parseErr)
				return nil
			}
			return matches
		}
		if err != nil {
			slog.Warn("CurseForge fingerprints: API error (retrying)", "attempt", attempt+1, "error", err)
		} else {
			slog.Warn("CurseForge fingerprints: HTTP error (retrying)", "attempt", attempt+1, "status", resp.StatusCode())
			if resp.StatusCode() != 408 && resp.StatusCode() != 429 && resp.StatusCode() < 500 {
				return nil
			}
		}
		if attempt+1 < fingerprintRetries {
			time.Sleep(time.Duration(attempt+1) * 300 * time.Millisecond)
		}
	}
	return nil
}

// Only exact matches identify the installed file. latestFiles and partialMatches
// may describe another loader/version or merely similar contents, so never use them.
func parseFingerprintMatches(data []byte, requested []uint32) (map[uint32]FingerprintMatch, error) {
	var response struct {
		Data *struct {
			ExactMatches []struct {
				File struct {
					ID              int      `json:"id"`
					ModID           int      `json:"modId"`
					GameID          int      `json:"gameId"`
					FileFingerprint uint32   `json:"fileFingerprint"`
					GameVersions    []string `json:"gameVersions"`
				} `json:"file"`
			} `json:"exactMatches"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}
	if response.Data == nil {
		return nil, fmt.Errorf("missing fingerprints data")
	}
	wanted := make(map[uint32]bool, len(requested))
	for _, fp := range requested {
		wanted[fp] = true
	}
	result := make(map[uint32]FingerprintMatch)
	ambiguous := make(map[uint32]bool)
	for _, match := range response.Data.ExactMatches {
		file := match.File
		fp := file.FileFingerprint
		if !wanted[fp] || file.ID <= 0 || file.ModID <= 0 || (file.GameID != 0 && file.GameID != curseForgeGameID) || ambiguous[fp] {
			continue
		}
		entry := FingerprintMatch{ModID: file.ModID, FileID: file.ID, GameVersions: file.GameVersions}
		if _, exists := result[fp]; exists {
			// Do not guess between colliding/ambiguous exact matches.
			delete(result, fp)
			ambiguous[fp] = true
			continue
		}
		result[fp] = entry
	}
	return result, nil
}

const curseForgeAPIKey = "$2a$10$ydk0TLDG/Gc6uPMdz7mad.iisj2TaMDytVcIW4gcVP231VKngLBKy"
