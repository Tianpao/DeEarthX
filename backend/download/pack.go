package download

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"dex/backend/dearth"
	"dex/backend/dearth/types"
	"dex/backend/modloader"
	"dex/backend/platform"
	"dex/backend/utils"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// ModpackService is the Wails service that orchestrates the full
// modpack processing pipeline (extract → parse → download mods →
// filter client-side mods → install modloader → optional zip/reveal).
type ModpackService struct{}

// NewModpackService creates a new ModpackService instance.
func NewModpackService() *ModpackService {
	return &ModpackService{}
}

// Processing mode constants.
const (
	ModeServer = "server"
)

// Total steps in the pipeline (reported via pack_step events).
//  1. 解析整合包   (parse)
//  2. 解压 overrides + 下载 mod (concurrent)
//  3. 过滤客户端 mod (filter)
//  4. 安装加载器    (install)
//  5. 完成          (complete)
const totalSteps = 5

// ProcessModpackFromPath reads a modpack file from disk and runs the full pipeline.
// Returns the instance install path immediately; progress is reported via Wails events.
func (s *ModpackService) ProcessModpackFromPath(path string, mode string, templateID string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("modpack path is required")
	}
	if mode == "" {
		mode = ModeServer
	}

	stat, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("failed to read modpack path: %w", err)
	}
	if stat.IsDir() {
		return s.start(nil, filepath.Clean(path), mode, templateID)
	}
	buffer, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read modpack file: %w", err)
	}

	return s.start(buffer, path, mode, templateID)
}

// ProcessModpack runs the full pipeline on an in-memory modpack buffer.
// Returns the instance install path immediately; progress is reported via Wails events.
func (s *ModpackService) ProcessModpack(buffer []byte, filename string, mode string, templateID string) (string, error) {
	if len(buffer) == 0 {
		return "", fmt.Errorf("modpack buffer is empty")
	}
	if mode == "" {
		mode = ModeServer
	}

	return s.start(buffer, filename, mode, templateID)
}

// start kicks off the async pipeline goroutine and returns the install path.
func (s *ModpackService) start(buffer []byte, filename string, mode string, templateID string) (string, error) {
	var directoryInfo *platform.ModpackInfo
	if buffer == nil {
		var err error
		directoryInfo, err = ReadVersionDirectory(filename)
		if err != nil {
			return "", err
		}
	}
	if mode == ModeServer {
		if _, err := utils.FindJava(utils.MinJavaMajor); err != nil {
			return "", fmt.Errorf("未检测到本机java环境 请安装java: %w", err)
		}
		if _, err := modloader.TemplateDataPath(templateID); err != nil {
			return "", err
		}
	}
	instanceName := sanitizeInstanceName(filename)
	installPath := filepath.Join(utils.GetAppDir(), "instance", instanceName)
	if directoryInfo != nil {
		if err := validateDirectoryDestination(filename, installPath); err != nil {
			return "", err
		}
	}

	if err := os.MkdirAll(installPath, 0o755); err != nil {
		return "", fmt.Errorf("failed to create instance directory: %w", err)
	}

	go s.runPipeline(buffer, filename, mode, instanceName, installPath, templateID, directoryInfo)

	return installPath, nil
}

// runPipeline is the core orchestration, executed in a goroutine.
// Each phase emits pack_step/pack_progress events; failures emit pack_error.
func (s *ModpackService) runPipeline(buffer []byte, filename, mode, instanceName, installPath, templateID string, directoryInfo *platform.ModpackInfo) {
	startTime := time.Now()

	fail := func(step string, err error) {
		emitEvent("pack_error", PackErrorEvent{
			Error: fmt.Sprintf("%s: %v", step, err),
		})
	}

	// --- Phase 1: Parse the modpack (extract nested mrpack, find manifest) ---
	emitStep("解析整合包", 1)

	info := directoryInfo
	var processed []byte
	var zipInfo *ZipInfo
	var plat platform.XPlatform
	var err error
	if info == nil {
		processed, err = ExtractMrpackFromZip(buffer, filename)
		if err != nil {
			fail("解析整合包失败", err)
			return
		}

		zipInfo, err = ProcessZipEntries(processed)
		if err != nil {
			fail("未找到整合包清单", err)
			return
		}

		platName := platform.WhatPlatform(zipInfo.ManifestType)
		if platName == "" {
			fail("无法识别整合包平台", fmt.Errorf("unknown manifest: %s", zipInfo.ManifestType))
			return
		}

		plat = platform.NewPlatform(platName)
		if plat == nil {
			fail("不支持的平台", fmt.Errorf("unsupported platform: %s", platName))
			return
		}

		info, err = plat.GetInfo(zipInfo.ManifestData)
		if err != nil {
			fail("解析清单信息失败", err)
			return
		}
	}

	emitEvent("pack_start", PackStartEvent{
		ModpackName:      instanceName,
		MinecraftVersion: info.Minecraft,
		LoaderType:       info.Loader,
		LoaderVersion:    info.LoaderVersion,
		Mode:             mode,
	})

	// --- Phase 2 & 3: Extract overrides and download mods concurrently ---
	emitStep("解压 overrides / 下载 mod", 2)

	var extractErr, downloadErr error
	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		defer wg.Done()
		progress := func(p UnzipProgress) {
			pct := 0
			if p.Total > 0 {
				pct = int(float64(p.Current) / float64(p.Total) * 100)
			}
			emitEvent("pack_progress", PackProgressEvent{
				Step:     "解压 overrides",
				Progress: pct,
			})
		}
		if directoryInfo != nil {
			extractErr = CopyVersionDirectory(filename, installPath, progress)
		} else {
			extractErr = UnzipOverrides(processed, instanceName, utils.GetAppDir(), progress)
		}
	}()

	go func() {
		defer wg.Done()
		if directoryInfo != nil {
			return // Local mods are copied, not resolved or downloaded from a manifest.
		}
		downloadErr = plat.DownloadFile(zipInfo.ManifestData, installPath, func(total, completed int, name string) {
			emitEvent("pack_download_progress", PackDownloadProgressEvent{
				Total:     total,
				Completed: completed,
				FileName:  filepath.Base(name),
			})
		})
	}()

	wg.Wait()

	if extractErr != nil {
		fail("解压 overrides 失败", extractErr)
		return
	}
	if downloadErr != nil {
		fail("下载 mod 失败", downloadErr)
		return
	}
	// Empty manifests/overrides also finish these phases without per-file callbacks.
	emitEvent("pack_progress", PackProgressEvent{Step: "解压 overrides", Progress: 100})
	emitEvent("pack_download_progress", PackDownloadProgressEvent{Total: 0, Completed: 0})

	// --- Phase 4: Filter client-side mods (skip for MC <= 1.12.2) ---
	if utils.VersionCompare(info.Minecraft, "1.12.2") == 1 {
		emitStep("过滤客户端 mod", 3)
		if err := s.filterMods(installPath); err != nil {
			// Filtering failures are non-fatal — log but continue
			slog.Warn("mod filter failed", "error", err)
			emitEvent("pack_filter_error", PackErrorEvent{Error: err.Error()})
		}
	}

	// --- Phase 5: Install modloader ---
	emitStep("安装加载器", 4)
	if err := s.installLoader(info, installPath, mode, templateID); err != nil {
		fail("安装加载器失败", err)
		return
	}

	// --- Completion: optional zip + reveal folder ---
	emitStep("完成", 5)

	duration := time.Since(startTime).Milliseconds()

	// Open-after-finish (oaf): reveal the instance folder
	if oaf, _ := utils.GlobalConfig.GetConfigValue("oaf").(bool); oaf {
		revealFolder(installPath)
	}

	emitEvent("pack_complete", PackCompleteEvent{
		InstallPath: installPath,
		ModpackName: instanceName,
		Duration:    duration,
	})
}

// filterMods runs the dearth ModFilterService against the mods/ directory
// in the install path, moving client-side mods to the mods/.clientmod subdirectory.
func (s *ModpackService) filterMods(installPath string) error {
	modsPath := filepath.Join(installPath, "mods")
	movePath := filepath.Join(modsPath, ".clientmod")

	// Build filter config from app config
	filterConfig := types.FilterConfig{
		Hashes:     boolConfig("filter.hashes", true),
		Dexpub:     boolConfig("filter.dexpub", true),
		Mixins:     boolConfig("filter.mixins", false),
		Modrinth:   boolConfig("filter.modrinth", true),
		Mcmod:      boolConfig("filter.mcmod", true),
		CurseForge: boolConfig("filter.curseforge", true),
	}

	mfs := dearth.NewModFilterService(modsPath, movePath, filterConfig)

	// Emit filter start with total mod count
	emitEvent("pack_filter_start", PackFilterStartEvent{
		TotalMods: countJars(modsPath),
	})

	started := time.Now()
	filtered, moved, err := mfs.FilterWithProgress(func(p dearth.FilterProgress) {
		emitEvent("pack_filter_progress", PackFilterProgressEvent{Current: p.Current, Total: p.Total, ModName: p.ModName})
	})
	if err != nil {
		return err
	}
	emitEvent("pack_filter_complete", PackFilterCompleteEvent{FilteredCount: filtered, MovedCount: moved, Duration: time.Since(started).Milliseconds()})
	return nil
}

// installLoader runs the appropriate modloader installation for the mode.
func (s *ModpackService) installLoader(info *platform.ModpackInfo, installPath, mode, templateID string) error {
	loader := info.Loader
	if loader == "" {
		return fmt.Errorf("no modloader specified in modpack")
	}

	if mode == ModeServer {
		// Server mode: full setup (Minecraft server jar + loader)
		// MLSetup handles both: Minecraft.Setup() then Loader.Setup()
		return modloader.MLSetup(loader, info.Minecraft, info.LoaderVersion, installPath, templateID)
	}

	// Client mode: lightweight install (download installer + write scripts)
	return modloader.DInstall(loader, info.Minecraft, info.LoaderVersion, installPath)
}

// --- Helpers ---

// emitStep emits a pack_step event with the given step label and index.
func emitStep(step string, index int) {
	emitEvent("pack_step", PackStepEvent{
		Step:       step,
		StepIndex:  index,
		TotalSteps: totalSteps,
	})
}

// sanitizeInstanceName derives a filesystem-safe instance name from a filename.
func sanitizeInstanceName(filename string) string {
	base := filepath.Base(filename)
	// Strip known modpack extensions
	for _, ext := range []string{".zip", ".mrpack"} {
		base = strings.TrimSuffix(base, ext)
	}
	// Replace characters that are problematic on the filesystem
	replacer := strings.NewReplacer(
		" ", "_",
		"/", "_",
		"\\", "_",
		":", "_",
		"*", "_",
		"?", "_",
		"\"", "_",
		"<", "_",
		">", "_",
		"|", "_",
	)
	clean := replacer.Replace(base)
	if clean == "" {
		clean = "modpack"
	}
	return clean
}

// boolConfig reads a boolean config value with a default fallback.
func boolConfig(key string, def bool) bool {
	v := utils.GlobalConfig.GetConfigValue(key)
	if b, ok := v.(bool); ok {
		return b
	}
	return def
}

// countJars counts the .jar files in a directory.
func countJars(dir string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	count := 0
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".jar") {
			count++
		}
	}
	return count
}

// revealFolder reveals the given directory in the platform's file manager.
func revealFolder(path string) {
	app := application.Get()
	if app == nil {
		// Running outside the Wails app (e.g. the mrtest CLI): nothing to reveal.
		return
	}
	if err := app.Env.OpenFileManager(path, false); err != nil {
		slog.Warn("failed to open file manager", "path", path, "error", err)
	}
}
