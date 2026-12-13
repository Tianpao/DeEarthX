package checker

import (
	"dex/backend/checker/platform"
	checkerutils "dex/backend/checker/utils"
)

// ModCheckResult is a single mod's check result returned to the frontend.
type ModCheckResult struct {
	Filename      string                          `json:"filename"`
	FilePath      string                          `json:"filePath"`
	ClientSide    string                          `json:"clientSide"`
	ServerSide    string                          `json:"serverSide"`
	Source        string                          `json:"source"`
	Checked       bool                            `json:"checked"`
	Errors        []string                        `json:"errors,omitempty"`
	AllResults    []any                           `json:"allResults"`
	MixinDetails  []platform.MixinClassInspection `json:"mixinDetails"`
	MixinCoverage []platform.MixinCoverage        `json:"mixinCoverage"`
	Moved         bool                            `json:"moved"`
}

// FilterProgress reports actual extraction, strategy and move stages, not a timer.
type FilterProgress struct {
	Current int    `json:"current"`
	Total   int    `json:"total"`
	ModName string `json:"modName"`
}

type FilterProgressFunc func(FilterProgress)

// ModMixinInspection contains local-only inspection results. No filtering or moving.
type ModMixinInspection struct {
	Filename string                          `json:"filename"`
	FilePath string                          `json:"filePath"`
	Details  []platform.MixinClassInspection `json:"details"`
}

// FilterConfig controls which filter strategies are enabled.
type FilterConfig struct {
	Hashes     bool `json:"hashes"`
	Dexpub     bool `json:"dexpub"`
	Mixins     bool `json:"mixins"`
	Modrinth   bool `json:"modrinth"`
	Mcmod      bool `json:"mcmod"`
	CurseForge bool `json:"curseforge"`
}

// FilterStrategy is the interface that all filter strategies must implement.
type FilterStrategy interface {
	Name() string
	Filter(files []checkerutils.FileInfo) ([]string, error)
}

// ModSide represents the compatibility side of a mod.
type ModSide string

const (
	ModSideRequired    ModSide = "required"
	ModSideOptional    ModSide = "optional"
	ModSideUnsupported ModSide = "unsupported"
	ModSideUnknown     ModSide = "unknown"
)

// MoveResult contains the result of moving client-side mods.
type MoveResult struct {
	Success int `json:"success"`
	Error   int `json:"error"`
	Skipped int `json:"skipped"`
}

// Options is a task snapshot; business constructors never read global configuration.
type Options struct {
	Filter     FilterConfig
	MirrorMode string
}
type FileMove struct {
	Source string
	Target string
	Status string
	Err    error
}
type FilterResult struct {
	Files      []checkerutils.FileInfo
	Identified []string
	Moves      []FileMove
	Move       MoveResult
}
