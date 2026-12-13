package checker

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"dex/backend/checker/platform"
	checkerutils "dex/backend/checker/utils"
)

// ModCheckService is the Wails service for the "筛选" (mod check) page.
// It scans a mods folder, identifies client-side mods, moves them into a
// .clientmod/<bundleName> folder, and returns per-mod results.
type ModCheckService struct{ options Options }

// NewModCheckService creates a new ModCheckService instance.
func NewModCheckService(options ...Options) *ModCheckService {
	return &ModCheckService{options: firstOptions(options)}
}

// CheckMods scans folderPath for client-side mods and moves them into
// <folderPath>/.clientmod/. Returns a result for every scanned jar.
func (s *ModCheckService) CheckMods(folderPath string) ([]ModCheckResult, error) {
	return s.CheckModsWithProgress(folderPath, nil)
}

func reportFilterProgress(fn FilterProgressFunc, percent int, name string) {
	if fn != nil {
		fn(FilterProgress{Current: percent, Total: 100, ModName: name})
	}
}

func extractWithProgress(extractor *checkerutils.FileExtractor, progress FilterProgressFunc, scanned func(int)) ([]checkerutils.FileInfo, error) {
	return extractor.ExtractFilesInfoWithScan(func(current, total int, name string) {
		percent := 0
		if total > 0 {
			percent = current * 25 / total
		}
		reportFilterProgress(progress, percent, "提取模组信息: "+name)
	}, scanned)
}

func (s *ModCheckService) CheckModsWithProgress(folderPath string, progress FilterProgressFunc) ([]ModCheckResult, error) {
	if folderPath == "" {
		return nil, fmt.Errorf("文件夹路径不能为空")
	}

	files, clientMods, err := identifyFiles(checkerutils.NewFileExtractor(folderPath), s.options.Filter, s.options.MirrorMode, progress, nil)
	if err != nil {
		return nil, err
	}

	// Move identified client-side mods into <folderPath>/.clientmod/
	movePath := filepath.Join(folderPath, ".clientmod")
	reportFilterProgress(progress, 85, "移动客户端模组")
	_, moves := NewFileOperator(movePath).MoveFiles(clientMods)
	moved := make(map[string]bool, len(moves))
	for _, move := range moves {
		moved[move.Source] = move.Status == "success"
	}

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
			MixinDetails: platform.InspectMixinClasses(f.Mixins),
		}
		r.MixinCoverage = platform.InspectMixinCoverage(f.Mixins, r.MixinDetails)
		if clientSet[f.Filename] {
			r.ClientSide = "required"
			r.ServerSide = "unsupported"
			r.Moved = moved[f.Filename]
			if !r.Moved {
				r.Errors = append(r.Errors, "识别为客户端模组，但未成功移入 .clientmod")
			}
		}
		results = append(results, r)
	}
	reportFilterProgress(progress, 100, "筛选完成")

	return results, nil
}

func (s *ModCheckService) InspectMixins(folderPath string) ([]ModMixinInspection, error) {
	info, err := os.Stat(folderPath)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("请选择模组文件夹")
	}
	files, err := checkerutils.NewFileExtractor(folderPath).ExtractFilesInfo()
	if err != nil {
		return nil, err
	}
	results := make([]ModMixinInspection, 0, len(files))
	for _, file := range files {
		results = append(results, ModMixinInspection{Filename: filepath.Base(file.Filename), FilePath: file.Filename, Details: platform.InspectMixinClasses(file.Mixins)})
	}
	return results, nil
}

// ModFilterService runs filtering for internal callers such as modpack installation.
type ModFilterService struct {
	extractor  *checkerutils.FileExtractor
	operator   *FileOperator
	config     FilterConfig
	mirrorMode string
}

func NewModFilterService(modsPath, movePath string, config FilterConfig, mirror ...string) *ModFilterService {
	return &ModFilterService{extractor: checkerutils.NewFileExtractor(modsPath), operator: NewFileOperator(movePath), config: config, mirrorMode: firstMirror(mirror)}
}

func (s *ModFilterService) Filter() error {
	_, _, err := s.FilterWithProgress(nil)
	return err
}

func (s *ModFilterService) FilterWithProgress(progress FilterProgressFunc) (int, int, error) {
	result, err := s.FilterResult(progress, nil)
	return len(result.Identified), result.Move.Success, err
}

// FilterResult shares scanning, strategy execution and true per-file move results.
// scanned is called once before extraction progress, using the same input scan.
func (s *ModFilterService) FilterResult(progress FilterProgressFunc, scanned func(int)) (FilterResult, error) {
	result := FilterResult{}
	files, mods, err := identifyFiles(s.extractor, s.config, s.mirrorMode, progress, scanned)
	result.Files = files
	if err != nil {
		// Internal callers historically receive the underlying error, whereas
		// the standalone check adds the phase context.
		return result, errors.Unwrap(err)
	}
	result.Identified = mods
	reportFilterProgress(progress, 85, "移动客户端模组")
	for i, mod := range mods {
		moved, moves := s.operator.MoveFiles([]string{mod})
		result.Move.Success += moved.Success
		result.Move.Skipped += moved.Skipped
		result.Move.Error += moved.Error
		result.Moves = append(result.Moves, moves...)
		reportFilterProgress(progress, 85+(i+1)*14/len(mods), "移动: "+filepath.Base(mod))
	}
	if result.Move.Error > 0 {
		return result, fmt.Errorf("%d 个客户端模组移动失败", result.Move.Error)
	}
	reportFilterProgress(progress, 100, "筛选完成")
	return result, nil
}

func identifyFiles(extractor *checkerutils.FileExtractor, config FilterConfig, mirror string, progress FilterProgressFunc, scanned func(int)) ([]checkerutils.FileInfo, []string, error) {
	files, err := extractWithProgress(extractor, progress, scanned)
	if err != nil {
		return nil, nil, fmt.Errorf("提取模组信息失败: %w", err)
	}
	mods, err := runFilterStrategies(files, config, mirror, progress)
	if err != nil {
		return files, nil, fmt.Errorf("识别客户端模组失败: %w", err)
	}
	return files, mods, nil
}

func (s *ModFilterService) IdentifyOnly() ([]string, error) {
	files, err := s.extractor.ExtractFilesInfo()
	if err != nil {
		return nil, fmt.Errorf("failed to extract file info: %w", err)
	}
	return runFilterStrategies(files, s.config, s.mirrorMode, nil)
}

func firstOptions(options []Options) Options {
	if len(options) > 0 {
		return options[0]
	}
	return Options{}
}
func firstMirror(options []string) string {
	if len(options) > 0 {
		return options[0]
	}
	return ""
}
