package modloader

import "dex/backend/modloader/platform"

type XModloader = platform.XModloader

type InstallMode string

const (
	ModeFull       InstallMode = "full"
	ModeManual     InstallMode = "manual"
	ModeStandalone InstallMode = "standalone"
)

type Options struct {
	BMCLAPI          bool
	Progress         func(string, any)
	DownloadProgress func(int, int, string)
	// Versions retains the caller's version/build cache for standalone JAR installs.
	Versions *platform.Versions
}

type InstallRequest struct {
	Loader        string
	Minecraft     string
	LoaderVersion string
	Path          string
	TemplateID    string
	Mode          InstallMode
	AutoInstall   bool
}

type ServerInstallStartEvent struct {
	ModpackName      string `json:"modpackName"`
	MinecraftVersion string `json:"minecraftVersion"`
	LoaderType       string `json:"loaderType"`
	LoaderVersion    string `json:"loaderVersion"`
}
type ServerInstallStepEvent struct {
	Step       string `json:"step"`
	StepIndex  int    `json:"stepIndex"`
	TotalSteps int    `json:"totalSteps"`
}
type ServerInstallProgressEvent struct {
	Step     string `json:"step"`
	Progress int    `json:"progress"`
}
type ServerInstallCompleteEvent struct {
	InstallPath string `json:"installPath"`
	Duration    int64  `json:"duration"`
}
type ServerInstallErrorEvent struct {
	Error string `json:"error"`
}
