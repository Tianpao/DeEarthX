// Command mrtest is a TEMPORARY headless (no-GUI) harness used to test the
// DeEarthX modpack -> server pipeline from the command line. It is NOT part of
// the shipped application and is deleted after testing.
//
// It faithfully replicates download.ModpackService.runPipeline (server mode,
// templateID="0") but calls each phase synchronously with timing so we can see
// exactly where it gets stuck or whether it succeeds. Wails events are not
// emitted (globalApp is nil in a headless run, and real events are dropped
// anyway), so progress is printed to stdout.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"dex/backend/dearth"
	"dex/backend/dearth/types"
	"dex/backend/download"
	"dex/backend/modloader"
	"dex/backend/platform"
	"dex/backend/utils"
)

func sanitizeInstanceName(filename string) string {
	base := filepath.Base(filename)
	for _, ext := range []string{".zip", ".mrpack"} {
		base = strings.TrimSuffix(base, ext)
	}
	replacer := strings.NewReplacer(
		" ", "_", "/", "_", "\\", "_", ":", "_", "*", "_", "?", "_", "\"", "_", "<", "_", ">", "_", "|", "_",
	)
	clean := replacer.Replace(base)
	if clean == "" {
		clean = "modpack"
	}
	return clean
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("usage: mrtest <mrpack-file> <appdir> [javaPath]")
		os.Exit(2)
	}
	mrpackPath := os.Args[1]
	appDir := os.Args[2]

	utils.NewConfigService() // initializes utils.GlobalConfig
	utils.SetAppDir(appDir)
	_ = utils.GlobalConfig.LoadConfigFromDisk(appDir)
	// Match shipped defaults (app's config.json / defaultConfig):
	utils.GlobalConfig.UpdateConfig("mirror.bmclapi", true)
	utils.GlobalConfig.UpdateConfig("mirror.mcimirror", "partial")
	utils.GlobalConfig.UpdateConfig("oaf", false) // never open a GUI folder
	if len(os.Args) >= 4 {
		utils.GlobalConfig.UpdateConfig("javaPath", os.Args[3])
	}

	overallStart := time.Now()
	stage := func(name string, start time.Time, err error) {
		d := time.Since(start).Round(time.Millisecond)
		if err != nil {
			fmt.Printf("STAGE %-34s FAIL after %-10s err=%v\n", name, d, err)
		} else {
			fmt.Printf("STAGE %-34s OK   after %-10s\n", name, d)
		}
	}

	buffer, err := os.ReadFile(mrpackPath)
	if err != nil {
		fmt.Println("FATAL cannot read modpack:", err)
		os.Exit(1)
	}
	fmt.Printf("modpack file: %s (%d bytes)\n", mrpackPath, len(buffer))

	instanceName := sanitizeInstanceName(mrpackPath)
	installPath := filepath.Join(appDir, "instance", instanceName)
	if err := os.MkdirAll(installPath, 0o755); err != nil {
		fmt.Println("FATAL mkdir instance:", err)
		os.Exit(1)
	}
	fmt.Println("instance name:", instanceName)
	fmt.Println("install path :", installPath)

	// --- Phase 1: Parse the modpack ---
	t := time.Now()
	fmt.Println("\n=== PHASE 1 解析整合包 ===")
	processed, err := download.ExtractMrpackFromZip(buffer, mrpackPath)
	if err != nil {
		stage("1.1 ExtractMrpackFromZip", t, err)
		fail("解析整合包失败", err, overallStart)
	}
	zipInfo, err := download.ProcessZipEntries(processed)
	if err != nil {
		stage("1.2 ProcessZipEntries", t, err)
		fail("未找到整合包清单", err, overallStart)
	}
	platName := platform.WhatPlatform(zipInfo.ManifestType)
	fmt.Println("manifest type:", zipInfo.ManifestType, "| platform:", platName, "| zip entries:", zipInfo.FileCount)
	if platName == "" {
		fail("无法识别整合包平台", fmt.Errorf("unknown manifest: %s", zipInfo.ManifestType), overallStart)
	}
	plat := platform.NewPlatform(platName)
	if plat == nil {
		fail("不支持的平台", fmt.Errorf("unsupported platform: %s", platName), overallStart)
	}
	info, err := plat.GetInfo(zipInfo.ManifestData)
	if err != nil {
		stage("1.3 GetInfo", t, err)
		fail("解析清单信息失败", err, overallStart)
	}
	stage("PHASE 1 parse", t, nil)
	fmt.Printf("  Minecraft=%s Loader=%s LoaderVersion=%s\n", info.Minecraft, info.Loader, info.LoaderVersion)

	// --- Phase 2+3: extract overrides + download mods concurrently ---
	t = time.Now()
	fmt.Println("\n=== PHASE 2/3 解压 overrides + 下载 mod (concurrent) ===")
	var extractErr, downloadErr error
	var dlDone, dlTotal int
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		extractErr = download.UnzipOverrides(processed, instanceName, appDir, nil)
	}()
	go func() {
		defer wg.Done()
		downloadErr = plat.DownloadFile(zipInfo.ManifestData, installPath, func(total, completed int, name string) {
			dlTotal, dlDone = total, completed
		})
	}()
	wg.Wait()
	stage("PHASE 2 overrides+download", t, nil)
	fmt.Printf("  overrides extract err=%v | mods downloaded=%d/%d err=%v\n", extractErr, dlDone, dlTotal, downloadErr)
	if extractErr != nil {
		fail("解压 overrides 失败", extractErr, overallStart)
	}
	if downloadErr != nil {
		fail("下载 mod 失败", downloadErr, overallStart)
	}

	// --- Phase 4: Filter client-side mods (skip for MC <= 1.12.2) ---
	if utils.VersionCompare(info.Minecraft, "1.12.2") == 1 {
		t = time.Now()
		fmt.Println("\n=== PHASE 4 过滤客户端 mod ===")
		modsPath := filepath.Join(installPath, "mods")
		movePath := filepath.Join(modsPath, ".clientmod")
		cfg := types.FilterConfig{Hashes: true, Dexpub: true, Mixins: false, Modrinth: true, Mcmod: true, CurseForge: true}
		mfs := dearth.NewModFilterService(modsPath, movePath, cfg)
		modsBefore := countJars(modsPath)
		err := mfs.Filter()
		// filtering failures are non-fatal in the real pipeline
		fmt.Printf("  mods before=%d after=%d moved-clientmod=%d\n", modsBefore, countJars(modsPath), countJars(movePath))
		if err != nil {
			fmt.Println("  (non-fatal) filter error:", err)
		}
		stage("PHASE 4 filter", t, nil)
	} else {
		fmt.Println("\n=== PHASE 4 skipped (MC <= 1.12.2) ===")
	}

	// --- Phase 5: Install modloader (server mode) ---
	t = time.Now()
	fmt.Println("\n=== PHASE 5 安装加载器 (server mode) ===")
	if info.Loader == "" {
		fail("安装加载器失败", fmt.Errorf("no modloader specified in modpack"), overallStart)
	}
	fmt.Printf("  MLSetup(loader=%s mcv=%s mlv=%s template=0)\n", info.Loader, info.Minecraft, info.LoaderVersion)
	// server-mode template validation, exactly like ModpackService.start
	if _, err := modloader.TemplateDataPath("0"); err != nil {
		fail("安装加载器失败", err, overallStart)
	}
	err = modloader.MLSetup(info.Loader, info.Minecraft, info.LoaderVersion, installPath, "0")
	if err != nil {
		stage("PHASE 5 installLoader", t, err)
		fail("安装加载器失败", err, overallStart)
	}
	stage("PHASE 5 installLoader", t, nil)

	// --- Summary of produced artifacts ---
	fmt.Println("\n=== RESULT ===")
	fmt.Println("PACK_COMPLETE  installPath=", installPath, " duration=", time.Since(overallStart).Round(time.Millisecond))
	printArtifacts(installPath)
	os.Exit(0)
}

func fail(step string, err error, overallStart time.Time) {
	fmt.Println("\n=== RESULT ===")
	fmt.Printf("PACK_ERROR  step=%s  err=%v  duration=%s\n", step, err, time.Since(overallStart).Round(time.Millisecond))
	os.Exit(1)
}

func countJars(dir string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".jar") {
			n++
		}
	}
	return n
}

func printArtifacts(root string) {
	key := []string{
		"eula.txt",
		"server.jar",
		"fabric-server-launch.jar",
		"fabric-server-launcher.jar",
		"forge-*-installer.jar",
		"run.bat", "run.sh",
		"start.bat", "start.sh", "startserver.sh", "serverstart.sh",
		"libraries", "mods",
		"minecraft_server.*.jar",
		"forge-*.jar",
		"neoforge-*.jar",
		"win_args.txt", "unix_args.txt", "user_jvm_args.txt",
	}
	for _, k := range key {
		matches, _ := filepath.Glob(filepath.Join(root, k))
		for _, m := range matches {
			rel, _ := filepath.Rel(root, m)
			info, _ := os.Stat(m)
			if info != nil && info.IsDir() {
				n := 0
				_ = filepath.Walk(m, func(_ string, _ os.FileInfo, _ error) error { n++; return nil })
				fmt.Printf("  [dir ] %s (%d entries)\n", rel, n-1)
			} else if info != nil {
				fmt.Printf("  [file] %s (%d bytes)\n", rel, info.Size())
			}
		}
	}
}
