package dearth

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"

	"dex/backend/dearth/strategies"
	"dex/backend/dearth/types"
	modutils "dex/backend/dearth/utils"
	"dex/backend/utils"
	"os"
)

// ModCheckResult is a single mod's check result returned to the frontend.
type ModCheckResult struct {
	Filename      string                            `json:"filename"`
	FilePath      string                            `json:"filePath"`
	ClientSide    string                            `json:"clientSide"`
	ServerSide    string                            `json:"serverSide"`
	Source        string                            `json:"source"`
	Checked       bool                              `json:"checked"`
	Errors        []string                          `json:"errors,omitempty"`
	AllResults    []any                             `json:"allResults"`
	MixinDetails  []strategies.MixinClassInspection `json:"mixinDetails"`
	MixinCoverage []strategies.MixinCoverage        `json:"mixinCoverage"`
	Moved         bool                              `json:"moved"`
}

// ModCheckService is the Wails service for the "筛选" (mod check) page.
// It scans a mods folder, identifies client-side mods, moves them into a
// .clientmod/<bundleName> folder, and returns per-mod results.
type ModCheckService struct{}

// NewModCheckService creates a new ModCheckService instance.
func NewModCheckService() *ModCheckService {
	return &ModCheckService{}
}

// CheckMods scans folderPath for client-side mods and moves them into
// <folderPath>/.clientmod/. Returns a result for every scanned jar.
func (s *ModCheckService) CheckMods(folderPath string) ([]ModCheckResult, error) {
	return s.CheckModsWithProgress(folderPath, nil)
}

// FilterProgress reports actual extraction, strategy and move stages, not a timer.
type FilterProgress struct {
	Current int    `json:"current"`
	Total   int    `json:"total"`
	ModName string `json:"modName"`
}

type FilterProgressFunc func(FilterProgress)

func reportFilterProgress(fn FilterProgressFunc, percent int, name string) {
	if fn != nil {
		fn(FilterProgress{Current: percent, Total: 100, ModName: name})
	}
}

func extractWithProgress(extractor *modutils.FileExtractor, progress FilterProgressFunc) ([]types.FileInfo, error) {
	return extractor.ExtractFilesInfoWithProgress(func(current, total int, name string) {
		percent := 0
		if total > 0 {
			percent = current * 25 / total
		}
		reportFilterProgress(progress, percent, "提取模组信息: "+name)
	})
}

func (s *ModCheckService) CheckModsWithProgress(folderPath string, progress FilterProgressFunc) ([]ModCheckResult, error) {
	if folderPath == "" {
		return nil, fmt.Errorf("文件夹路径不能为空")
	}

	files, err := extractWithProgress(modutils.NewFileExtractor(folderPath), progress)
	if err != nil {
		return nil, fmt.Errorf("提取模组信息失败: %w", err)
	}

	config := types.FilterConfig{
		Hashes:     boolConfig("filter.hashes", true),
		Dexpub:     boolConfig("filter.dexpub", true),
		Mixins:     boolConfig("filter.mixins", false),
		Modrinth:   boolConfig("filter.modrinth", true),
		Mcmod:      boolConfig("filter.mcmod", true),
		CurseForge: boolConfig("filter.curseforge", true),
	}

	clientMods, err := RunFilterStrategiesWithProgress(files, config, progress)
	if err != nil {
		return nil, fmt.Errorf("识别客户端模组失败: %w", err)
	}

	// Move identified client-side mods into <folderPath>/.clientmod/
	movePath := filepath.Join(folderPath, ".clientmod")
	reportFilterProgress(progress, 85, "移动客户端模组")
	modutils.NewFileOperator(movePath).MoveClientSideMods(clientMods)

	clientSet := make(map[string]bool, len(clientMods))
	for _, p := range clientMods {
		clientSet[p] = true
	}

	results := make([]ModCheckResult, 0, len(files))
	for _, f := range files {
		reportFilterProgress(progress, 85+len(results)*15/max(1, len(files)), filepath.Base(f.Filename))
		r := ModCheckResult{
			Filename:     filepath.Base(f.Filename),
			FilePath:     f.Filename,
			ClientSide:   "unknown",
			ServerSide:   "unknown",
			Source:       "local",
			Checked:      true,
			AllResults:   []any{},
			MixinDetails: strategies.InspectMixinClasses(f.Mixins),
		}
		r.MixinCoverage = strategies.InspectMixinCoverage(f.Mixins, r.MixinDetails)
		if clientSet[f.Filename] {
			r.ClientSide = "required"
			r.ServerSide = "unsupported"
			_, sourceErr := os.Stat(f.Filename)
			_, targetErr := os.Stat(filepath.Join(movePath, filepath.Base(f.Filename)))
			r.Moved = os.IsNotExist(sourceErr) && targetErr == nil
			if !r.Moved {
				r.Errors = append(r.Errors, "识别为客户端模组，但未成功移入 .clientmod")
			}
		}
		results = append(results, r)
	}
	reportFilterProgress(progress, 100, "筛选完成")

	return results, nil
}

// ModMixinInspection contains local-only inspection results. No filtering or moving.
type ModMixinInspection struct {
	Filename string                            `json:"filename"`
	FilePath string                            `json:"filePath"`
	Details  []strategies.MixinClassInspection `json:"details"`
}

func (s *ModCheckService) InspectMixins(folderPath string) ([]ModMixinInspection, error) {
	info, err := os.Stat(folderPath)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("请选择模组文件夹")
	}
	files, err := modutils.NewFileExtractor(folderPath).ExtractFilesInfo()
	if err != nil {
		return nil, err
	}
	results := make([]ModMixinInspection, 0, len(files))
	for _, file := range files {
		results = append(results, ModMixinInspection{Filename: filepath.Base(file.Filename), FilePath: file.Filename, Details: strategies.InspectMixinClasses(file.Mixins)})
	}
	return results, nil
}

// MoveInspectedMods moves only explicitly selected regular jars directly inside folderPath.
func (s *ModCheckService) MoveInspectedMods(folderPath string, filenames []string) (types.MoveResult, error) {
	root, err := filepath.Abs(folderPath)
	if err != nil {
		return types.MoveResult{}, err
	}
	info, err := os.Stat(root)
	if err != nil {
		return types.MoveResult{}, err
	}
	if !info.IsDir() {
		return types.MoveResult{}, fmt.Errorf("请选择模组文件夹")
	}
	destination := filepath.Join(root, ".clientmod")
	if info, err := os.Lstat(destination); err == nil && (!info.IsDir() || info.Mode()&os.ModeSymlink != 0) {
		return types.MoveResult{}, fmt.Errorf(".clientmod 必须是真实目录")
	} else if err != nil && !os.IsNotExist(err) {
		return types.MoveResult{}, err
	}
	var paths []string
	seen := map[string]bool{}
	for _, name := range filenames {
		if filepath.Base(name) != name || strings.ContainsAny(name, "/\\:") || !strings.HasSuffix(strings.ToLower(name), ".jar") {
			return types.MoveResult{}, fmt.Errorf("无效的模组文件名: %s", name)
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		path := filepath.Join(root, name)
		info, err := os.Lstat(path)
		if err != nil {
			return types.MoveResult{}, err
		}
		if !info.Mode().IsRegular() {
			return types.MoveResult{}, fmt.Errorf("只能移动普通 JAR 文件: %s", name)
		}
		// Never overwrite a previously quarantined mod with the same name.
		if _, err := os.Lstat(filepath.Join(destination, name)); err == nil {
			return types.MoveResult{}, fmt.Errorf("目标已存在: %s", name)
		} else if !os.IsNotExist(err) {
			return types.MoveResult{}, err
		}
		paths = append(paths, path)
	}
	return modutils.NewFileOperator(destination).MoveClientSideMods(paths), nil
}

// boolConfig reads a boolean config value, falling back to a default.
func boolConfig(key string, def bool) bool {
	v := utils.GlobalConfig.GetConfigValue(key)
	if b, ok := v.(bool); ok {
		return b
	}
	return def
}

// ModFilterService runs filtering for internal callers such as modpack installation.
type ModFilterService struct {
	extractor *modutils.FileExtractor
	operator  *modutils.FileOperator
	config    types.FilterConfig
}

func NewModFilterService(modsPath, movePath string, config types.FilterConfig) *ModFilterService {
	return &ModFilterService{extractor: modutils.NewFileExtractor(modsPath), operator: modutils.NewFileOperator(movePath), config: config}
}

func (s *ModFilterService) Filter() error {
	_, _, err := s.FilterWithProgress(nil)
	return err
}

func (s *ModFilterService) FilterWithProgress(progress FilterProgressFunc) (int, int, error) {
	files, err := extractWithProgress(s.extractor, progress)
	if err != nil {
		return 0, 0, err
	}
	mods, err := RunFilterStrategiesWithProgress(files, s.config, progress)
	if err != nil {
		return 0, 0, err
	}
	reportFilterProgress(progress, 85, "移动客户端模组")
	result := types.MoveResult{}
	for i, mod := range mods {
		moved := s.operator.MoveClientSideMods([]string{mod})
		result.Success += moved.Success
		result.Skipped += moved.Skipped
		result.Error += moved.Error
		reportFilterProgress(progress, 85+(i+1)*14/len(mods), "移动: "+filepath.Base(mod))
	}
	slog.Info("Mod filter complete", "moved", result.Success, "skipped", result.Skipped, "errors", result.Error)
	if result.Error > 0 {
		return len(mods), result.Success, fmt.Errorf("%d 个客户端模组移动失败", result.Error)
	}
	reportFilterProgress(progress, 100, "筛选完成")
	return len(mods), result.Success, nil
}

func (s *ModFilterService) IdentifyOnly() ([]string, error) {
	files, err := s.extractor.ExtractFilesInfo()
	if err != nil {
		return nil, fmt.Errorf("failed to extract file info: %w", err)
	}
	return RunFilterStrategies(files, s.config)
}

// RunFilterStrategies resolves source priority and consensus without moving files.
// Galaxy decisions take precedence; server verdicts veto lower-confidence Mixin inference.
func RunFilterStrategies(files []types.FileInfo, config types.FilterConfig) ([]string, error) {
	return RunFilterStrategiesWithProgress(files, config, nil)
}

func RunFilterStrategiesWithProgress(files []types.FileInfo, config types.FilterConfig, progress FilterProgressFunc) ([]string, error) {
	var clientMods []string
	gsDecided, skipForMixin := map[string]bool{}, map[string]bool{}
	if config.Dexpub {
		reportFilterProgress(progress, 25, "Galaxy 筛选")
		filter := strategies.NewDexpubFilter()
		mods, err := filter.Filter(files)
		if err != nil {
			slog.Error("Dexpub filter error", "error", err)
		} else {
			serverMods, _ := filter.GetServerMods(files)
			for _, paths := range [][]string{mods, serverMods} {
				for _, path := range paths {
					gsDecided[path] = true
					skipForMixin[path] = true
				}
			}
			clientMods = append(clientMods, mods...)
		}
	}
	var modrinthVerdicts map[string]types.SideVerdict
	if config.Hashes || config.Modrinth {
		reportFilterProgress(progress, 35, "Hash / Modrinth 筛选")
		remaining := filterUndecided(files, gsDecided)
		hashCh, modrinthCh := make(chan map[string]types.SideVerdict, 1), make(chan map[string]types.SideVerdict, 1)
		if config.Hashes {
			go func() { hashCh <- strategies.NewHashFilter().Verdicts(remaining) }()
		} else {
			hashCh <- nil
		}
		if config.Modrinth {
			go func() { modrinthCh <- strategies.NewModrinthFilter().Verdicts(remaining) }()
		} else {
			modrinthCh <- nil
		}
		modrinthVerdicts = mergeVerdicts(<-hashCh, <-modrinthCh)
		for filename, v := range modrinthVerdicts {
			if v == types.VerdictClient {
				skipForMixin[filename] = true
				clientMods = append(clientMods, filename)
			}
		}
	}
	var fingerprints map[uint32]strategies.FingerprintMatch
	if config.CurseForge || config.Mcmod {
		reportFilterProgress(progress, 50, "查询 CurseForge 指纹")
		fingerprints = strategies.ResolveFingerprints(allFingerprints(files))
	}
	var mcmodVerdicts, cfVerdicts map[string]types.SideVerdict
	if config.Mcmod {
		reportFilterProgress(progress, 60, "MCMod 筛选")
		filter := strategies.NewMcmodFilter()
		filter.SetSharedFingerprints(fingerprints)
		mcmodVerdicts = filter.Verdicts(filterUndecided(files, skipForMixin))
		for filename, v := range mcmodVerdicts {
			if v == types.VerdictClient {
				skipForMixin[filename] = true
				clientMods = append(clientMods, filename)
			}
		}
	}
	if config.CurseForge {
		reportFilterProgress(progress, 70, "CurseForge 筛选")
		filter := strategies.NewCurseForgeFilter()
		filter.SetSharedFingerprints(fingerprints)
		cfVerdicts = filter.Verdicts(filterUndecided(files, skipForMixin))
		for filename, v := range cfVerdicts {
			if v == types.VerdictClient && consensusAllows(filename, modrinthVerdicts, mcmodVerdicts) {
				skipForMixin[filename] = true
				clientMods = append(clientMods, filename)
			}
		}
	}
	for _, verdicts := range []map[string]types.SideVerdict{modrinthVerdicts, mcmodVerdicts, cfVerdicts} {
		for filename, v := range verdicts {
			if v == types.VerdictServer {
				skipForMixin[filename] = true
			}
		}
	}
	if config.Mixins {
		reportFilterProgress(progress, 80, "Mixin 静态检查")
		mods, err := strategies.NewMixinFilter().Filter(filterUndecided(files, skipForMixin))
		if err != nil {
			slog.Error("Mixin filter error", "error", err)
		} else {
			clientMods = append(clientMods, mods...)
		}
	}
	return deduplicate(clientMods), nil
}

func mergeVerdicts(maps ...map[string]types.SideVerdict) map[string]types.SideVerdict {
	merged := make(map[string]types.SideVerdict)
	for _, m := range maps {
		for filename, v := range m {
			if v == types.VerdictServer || (v == types.VerdictClient && merged[filename] != types.VerdictServer) {
				merged[filename] = v
			}
		}
	}
	return merged
}

func consensusAllows(filename string, modrinth, mcmod map[string]types.SideVerdict) bool {
	mv, cv := modrinth[filename], mcmod[filename]
	if mv == types.VerdictUnknown && cv == types.VerdictUnknown {
		return true
	}
	if mv == types.VerdictServer || cv == types.VerdictServer {
		return false
	}
	return mv == types.VerdictClient || cv == types.VerdictClient
}

func allFingerprints(files []types.FileInfo) []uint32 {
	var result []uint32
	for _, f := range files {
		if f.Murmur2 != 0 {
			result = append(result, f.Murmur2)
		}
	}
	return result
}

func filterUndecided(files []types.FileInfo, decided map[string]bool) []types.FileInfo {
	var result []types.FileInfo
	for _, f := range files {
		if !decided[f.Filename] {
			result = append(result, f)
		}
	}
	return result
}

func deduplicate(items []string) []string {
	seen := map[string]bool{}
	var result []string
	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}
	return result
}
