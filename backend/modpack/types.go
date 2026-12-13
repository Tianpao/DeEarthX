package modpack

import (
	"dex/backend/checker"
	"dex/backend/modloader"
	"dex/backend/modpack/platform"
)

type UnzipProgress = platform.UnzipProgress
type Options struct {
	Checker         checker.Options
	Installer       modloader.Options
	MirrorMode      string
	OpenAfterFinish bool
	Progress        func(string, any)
	Reveal          func(string)
}

// --- Modpack Processing Events (orchestrator) ---

// PackStartEvent is emitted when a modpack processing begins.
type PackStartEvent struct {
	ModpackName      string `json:"modpackName"`
	MinecraftVersion string `json:"minecraftVersion"`
	LoaderType       string `json:"loaderType"`
	LoaderVersion    string `json:"loaderVersion"`
	Mode             string `json:"mode"` // "server" or "client"
}

// PackStepEvent is emitted when the processing advances to a new major step.
type PackStepEvent struct {
	Step       string `json:"step"`
	StepIndex  int    `json:"stepIndex"`
	TotalSteps int    `json:"totalSteps"`
}

// PackProgressEvent is emitted to report progress within the current step.
type PackProgressEvent struct {
	Step     string `json:"step"`
	Progress int    `json:"progress"`
}

// PackDownloadProgressEvent is emitted during mod file downloads.
type PackDownloadProgressEvent struct {
	Total     int    `json:"total"`
	Completed int    `json:"completed"`
	FileName  string `json:"fileName"`
}

// PackFilterStartEvent is emitted when mod filtering begins.
type PackFilterStartEvent struct {
	TotalMods int `json:"totalMods"`
}

// PackFilterProgressEvent is emitted during mod filtering.
type PackFilterProgressEvent struct {
	Current int    `json:"current"`
	Total   int    `json:"total"`
	ModName string `json:"modName"`
}

// PackFilterCompleteEvent is emitted when mod filtering finishes.
type PackFilterCompleteEvent struct {
	Duration      int64 `json:"duration"`
	FilteredCount int   `json:"filteredCount"`
	MovedCount    int   `json:"movedCount"`
}

// PackCompleteEvent is emitted when modpack processing finishes successfully.
type PackCompleteEvent struct {
	InstallPath string `json:"installPath"`
	ModpackName string `json:"modpackName"`
	Duration    int64  `json:"duration"` // milliseconds
}

// PackErrorEvent is emitted when modpack processing fails.
type PackErrorEvent struct {
	Error string `json:"error"`
}

type ModpackPreview struct {
	Size          int64  `json:"size"`
	Platform      string `json:"platform"`
	Directory     bool   `json:"directory"`
	Name          string `json:"name"`
	Minecraft     string `json:"minecraft"`
	Loader        string `json:"loader"`
	LoaderVersion string `json:"loaderVersion"`
	Error         string `json:"error"`
}

// ZipInfo contains parsed information from a modpack ZIP.
type ZipInfo struct {
	ManifestType string         // "manifest.json", "modrinth.index.json" or "mmc-pack.json"
	ManifestData map[string]any // parsed manifest content
	FileCount    int            // total entries in the ZIP
	archiveRoot  string         // instance directory prefix for MultiMC exports
}
