package checker

import (
	"log/slog"

	"dex/backend/checker/platform"
	checkerutils "dex/backend/checker/utils"
)

// RunFilterStrategies resolves source priority and consensus without moving files.
// Galaxy decisions take precedence; server verdicts veto lower-confidence Mixin inference.
func RunFilterStrategies(files []checkerutils.FileInfo, config FilterConfig) ([]string, error) {
	return RunFilterStrategiesWithProgress(files, config, nil)
}

func RunFilterStrategiesWithProgress(files []checkerutils.FileInfo, config FilterConfig, progress FilterProgressFunc) ([]string, error) {
	return runFilterStrategies(files, config, "", progress)
}

func runFilterStrategies(files []checkerutils.FileInfo, config FilterConfig, mirror string, progress FilterProgressFunc) ([]string, error) {
	var clientMods []string
	gsDecided, skipForMixin := map[string]bool{}, map[string]bool{}
	if config.Dexpub {
		reportFilterProgress(progress, 25, "Galaxy 筛选")
		filter := platform.NewDexpubFilter()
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
	var modrinthVerdicts map[string]checkerutils.SideVerdict
	if config.Hashes || config.Modrinth {
		reportFilterProgress(progress, 35, "Hash / Modrinth 筛选")
		remaining := filterUndecided(files, gsDecided)
		hashCh, modrinthCh := make(chan map[string]checkerutils.SideVerdict, 1), make(chan map[string]checkerutils.SideVerdict, 1)
		if config.Hashes {
			go func() { hashCh <- platform.NewHashFilter(mirror).Verdicts(remaining) }()
		} else {
			hashCh <- nil
		}
		if config.Modrinth {
			go func() { modrinthCh <- platform.NewModrinthFilter(mirror).Verdicts(remaining) }()
		} else {
			modrinthCh <- nil
		}
		modrinthVerdicts = mergeVerdicts(<-hashCh, <-modrinthCh)
		for filename, v := range modrinthVerdicts {
			if v == checkerutils.VerdictClient {
				skipForMixin[filename] = true
				clientMods = append(clientMods, filename)
			}
		}
	}
	var fingerprints map[uint32]platform.FingerprintMatch
	if config.CurseForge || config.Mcmod {
		reportFilterProgress(progress, 50, "查询 CurseForge 指纹")
		fingerprints = platform.ResolveFingerprints(allFingerprints(files), mirror)
	}
	var mcmodVerdicts, cfVerdicts map[string]checkerutils.SideVerdict
	if config.Mcmod {
		reportFilterProgress(progress, 60, "MCMod 筛选")
		filter := platform.NewMcmodFilter()
		filter.SetSharedFingerprints(fingerprints)
		mcmodVerdicts = filter.Verdicts(filterUndecided(files, skipForMixin))
		for filename, v := range mcmodVerdicts {
			if v == checkerutils.VerdictClient {
				skipForMixin[filename] = true
				clientMods = append(clientMods, filename)
			}
		}
	}
	if config.CurseForge {
		reportFilterProgress(progress, 70, "CurseForge 筛选")
		filter := platform.NewCurseForgeFilter()
		filter.SetSharedFingerprints(fingerprints)
		cfVerdicts = filter.Verdicts(filterUndecided(files, skipForMixin))
		for filename, v := range cfVerdicts {
			if v == checkerutils.VerdictClient && consensusAllows(filename, modrinthVerdicts, mcmodVerdicts) {
				skipForMixin[filename] = true
				clientMods = append(clientMods, filename)
			}
		}
	}
	for _, verdicts := range []map[string]checkerutils.SideVerdict{modrinthVerdicts, mcmodVerdicts, cfVerdicts} {
		for filename, v := range verdicts {
			if v == checkerutils.VerdictServer {
				skipForMixin[filename] = true
			}
		}
	}
	if config.Mixins {
		reportFilterProgress(progress, 80, "Mixin 静态检查")
		mods, err := platform.NewMixinFilter().Filter(filterUndecided(files, skipForMixin))
		if err != nil {
			slog.Error("Mixin filter error", "error", err)
		} else {
			clientMods = append(clientMods, mods...)
		}
	}
	return deduplicate(clientMods), nil
}

func mergeVerdicts(maps ...map[string]checkerutils.SideVerdict) map[string]checkerutils.SideVerdict {
	merged := make(map[string]checkerutils.SideVerdict)
	for _, m := range maps {
		for filename, v := range m {
			if v == checkerutils.VerdictServer || (v == checkerutils.VerdictClient && merged[filename] != checkerutils.VerdictServer) {
				merged[filename] = v
			}
		}
	}
	return merged
}

func consensusAllows(filename string, modrinth, mcmod map[string]checkerutils.SideVerdict) bool {
	mv, cv := modrinth[filename], mcmod[filename]
	if mv == checkerutils.VerdictUnknown && cv == checkerutils.VerdictUnknown {
		return true
	}
	if mv == checkerutils.VerdictServer || cv == checkerutils.VerdictServer {
		return false
	}
	return mv == checkerutils.VerdictClient || cv == checkerutils.VerdictClient
}

func allFingerprints(files []checkerutils.FileInfo) []uint32 {
	var result []uint32
	for _, f := range files {
		if f.Murmur2 != 0 {
			result = append(result, f.Murmur2)
		}
	}
	return result
}

func filterUndecided(files []checkerutils.FileInfo, decided map[string]bool) []checkerutils.FileInfo {
	var result []checkerutils.FileInfo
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
