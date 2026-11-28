package strategies

import (
	"log/slog"
	"strings"

	"dex/backend/dearth/types"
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

func (cf *CurseForgeFilter) Filter(files []types.FileInfo) ([]string, error) {
	verdicts := cf.Verdicts(files)
	var clientMods []string
	for f, v := range verdicts {
		if v == types.VerdictClient {
			clientMods = append(clientMods, f)
		}
	}
	return clientMods, nil
}

// Verdicts returns, per file, how CurseForge (by fingerprint) classifies it:
// VerdictClient for a Client-only tag, VerdictServer otherwise for matched files.
// Unmatched files stay unknown. Server means retain by policy, not verified safety.
func (cf *CurseForgeFilter) Verdicts(files []types.FileInfo) map[string]types.SideVerdict {
	result := make(map[string]types.SideVerdict)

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
		if verdict := curseForgeSideVerdict(match.GameVersions); verdict != types.VerdictUnknown {
			result[file.Filename] = verdict
		}
	}

	return result
}

// hasClientOnly reports whether the gameVersions list marks a mod as client-only,
// i.e. it includes "Client" but not "Server".
func hasClientOnly(gameVersions []string) bool {
	return curseForgeSideVerdict(gameVersions) == types.VerdictClient
}

func curseForgeSideVerdict(gameVersions []string) types.SideVerdict {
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
		return types.VerdictServer
	}
	if hasClient {
		return types.VerdictClient
	}
	return types.VerdictServer
}
