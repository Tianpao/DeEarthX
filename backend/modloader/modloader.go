package modloader

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"dex/backend/modloader/platform"
	"dex/backend/template"
	"dex/backend/utils"
)

// NewModloader selects an implementation without changing global configuration.
func NewModloader(loader, minecraft, version, path string, options ...Options) XModloader {
	var opts Options
	if len(options) > 0 {
		opts = options[0]
	}
	switch loader {
	case "forge":
		return platform.NewForge(minecraft, version, path, opts.BMCLAPI)
	case "neoforge":
		return platform.NewNeoForge(minecraft, version, path, opts.BMCLAPI)
	case "fabric", "fabric-loader":
		return platform.NewFabric(minecraft, version, path, opts.BMCLAPI)
	default:
		return platform.NewMinecraft(loader, minecraft, version, path, opts.BMCLAPI)
	}
}

// Install is the common entry for pack installation and standalone installation.
// Mode-specific checks, script names and cleanup policies are intentionally kept.
func Install(request InstallRequest, options Options) error {
	started := time.Now()
	emit := func(name string, data any) {
		if options.Progress != nil {
			options.Progress(name, data)
		}
	}
	step := func(label string, index int) {
		emit("server_install_step", ServerInstallStepEvent{Step: label, StepIndex: index, TotalSteps: 2})
	}
	progress := options.DownloadProgress
	if request.Mode == ModeStandalone {
		emit("server_install_start", ServerInstallStartEvent{ModpackName: "Server Install", MinecraftVersion: request.Minecraft, LoaderType: request.Loader, LoaderVersion: request.LoaderVersion})
		progress = func(total, completed int, name string) {
			percent := 100
			if total > 0 {
				percent = completed * 100 / total
			}
			if name != "" {
				name = filepath.Base(name)
			}
			emit("server_install_progress", ServerInstallProgressEvent{Step: name, Progress: percent})
		}
	}
	if platform.ServerProjectURL(request.Loader) != "" && request.Mode == ModeStandalone {
		versions := options.Versions
		if versions == nil {
			versions = platform.NewVersions(options.BMCLAPI)
		}
		if err := versions.DownloadServerJar(request.Loader, request.Minecraft, request.LoaderVersion, request.Path, progress); err != nil {
			return err
		}
	} else if request.Mode == ModeFull && request.TemplateID != "" && request.TemplateID != "0" {
		return template.Apply(request.TemplateID, request.Path)
	} else {
		if _, err := utils.JavaCommand(); err != nil {
			return err
		}
		loader := NewModloader(request.Loader, request.Minecraft, request.LoaderVersion, request.Path, options)
		loader.SetProgress(progress)
		if request.Mode == ModeManual || (request.Mode == ModeStandalone && !request.AutoInstall) {
			step("下载安装器", 1)
			if err := loader.Installer(); err != nil {
				if request.Mode == ModeManual {
					return fmt.Errorf("installer download failed: %w", err)
				}
				return err
			}
			step("生成安装脚本", 2)
			if err := writeInstallScripts(loader, request); err != nil {
				return err
			}
		} else {
			step("安装 Minecraft 服务端", 1)
			minecraft := platform.NewMinecraft(request.Loader, request.Minecraft, request.LoaderVersion, request.Path, options.BMCLAPI)
			minecraft.SetProgress(progress)
			if err := minecraft.Setup(); err != nil {
				if request.Mode == ModeFull {
					return fmt.Errorf("minecraft server setup failed: %w", err)
				}
				return err
			}
			step("安装 "+LoaderDisplayName(request.Loader)+" 加载器", 2)
			if err := loader.Setup(); err != nil {
				if request.Mode == ModeFull {
					return fmt.Errorf("mod loader setup failed: %w", err)
				}
				return err
			}
			if request.Mode == ModeFull {
				cleanupInstallFiles(request.Path)
			}
		}
	}
	if request.Mode == ModeStandalone {
		emit("server_install_complete", ServerInstallCompleteEvent{InstallPath: request.Path, Duration: time.Since(started).Milliseconds()})
	}
	return nil
}

func MLSetup(loader, minecraft, version, path string, templates ...string) error {
	id := ""
	if len(templates) > 0 {
		id = templates[0]
	}
	return Install(InstallRequest{Loader: loader, Minecraft: minecraft, LoaderVersion: version, Path: path, TemplateID: id, Mode: ModeFull}, Options{})
}

func DInstall(loader, minecraft, version, path string) error {
	return Install(InstallRequest{Loader: loader, Minecraft: minecraft, LoaderVersion: version, Path: path, Mode: ModeManual}, Options{})
}

func StartInstall(loader, minecraft, version string, auto bool, options Options) (string, error) {
	if loader == "" || minecraft == "" || version == "" {
		return "", fmt.Errorf("missing required parameters: loader, mcVersion, loaderVersion")
	}
	if platform.ServerProjectURL(loader) != "" && !platform.ValidServerVersion(minecraft, version) {
		return "", fmt.Errorf("invalid Minecraft version or build number")
	}
	timestamp := fmt.Sprintf("%d", time.Now().UnixMilli())[6:10]
	path := filepath.Join(utils.GetAppDir(), "instance", fmt.Sprintf("%s-%s-%s-%s", minecraft, LoaderDisplayName(loader), version, timestamp))
	if err := os.MkdirAll(path, 0755); err != nil {
		return "", fmt.Errorf("failed to create install directory: %w", err)
	}
	go func() {
		if err := Install(InstallRequest{Loader: loader, Minecraft: minecraft, LoaderVersion: version, Path: path, Mode: ModeStandalone, AutoInstall: auto}, options); err != nil && options.Progress != nil {
			options.Progress("server_install_error", ServerInstallErrorEvent{Error: err.Error()})
		}
	}()
	return path, nil
}

func LoaderDisplayName(loader string) string {
	switch loader {
	case "forge":
		return "Forge"
	case "neoforge":
		return "NeoForge"
	case "fabric", "fabric-loader":
		return "Fabric"
	case "paper":
		return "Paper"
	case "folia":
		return "Folia"
	case "purpur":
		return "Purpur"
	default:
		return loader
	}
}

func cleanupInstallFiles(path string) {
	for _, pattern := range []string{"forge-*-installer.jar", "fabric-installer.jar", "*.log", "installer.log", "*.downloading"} {
		matches, _ := filepath.Glob(filepath.Join(path, pattern))
		for _, match := range matches {
			os.Remove(match)
		}
	}
	matches, _ := filepath.Glob(filepath.Join(path, "libraries", "**", "*.downloading"))
	for _, match := range matches {
		os.Remove(match)
	}
	slog.Debug("installation cleanup complete", "path", path)
}
