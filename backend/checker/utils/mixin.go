package utils

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"sort"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// mixinConfig mirrors the fields of a SpongePowered mixin config JSON we care about.
type mixinConfig struct {
	Package     string   `json:"package"`
	Mixins      []string `json:"mixins"`
	Server      []string `json:"server"`
	Client      []string `json:"client"`
	Environment string   `json:"environment"`
	Plugin      string   `json:"plugin"`
	Required    *bool    `json:"required"`
	Refmap      string   `json:"refmap"`
}

// extractMixins extracts mixin configuration JSON files from a jar, along with
// the bytecode of every mixin class referenced by each config. Only the classes
// named in the config are read (bounded by maxMixinClasses), so the scan stays
// cheap even for large jars.
func extractMixins(fileData []byte) []MixinFile {
	budget := 64 << 20
	nestedBudget := 32 << 20
	configs := 0
	return extractMixinsBounded(fileData, 0, &budget, &nestedBudget, &configs)
}

func extractMixinsBounded(fileData []byte, depth int, budget, nestedBudget, configs *int) []MixinFile {
	var mixins []MixinFile
	r, err := zip.NewReader(bytes.NewReader(fileData), int64(len(fileData)))
	if err != nil {
		return mixins
	}

	// Index entries by name for O(1) class lookup.
	entryByName := make(map[string]*zip.File, len(r.File))
	for _, f := range r.File {
		entryByName[f.Name] = f
	}

	registrations := mixinRegistrations(entryByName)
	seen := make(map[string]bool)
	addConfig := func(name, environment string, registered bool) {
		if seen[name] {
			return
		}
		seen[name] = true
		mf := MixinFile{Name: name, Environment: environment, Registered: registered}
		if *configs >= 256 || *budget <= 0 {
			mf.Incomplete = true
			mf.Warnings = []string{"超过单 JAR 配置数或 class 总字节预算，未读取此配置"}
			mixins = append(mixins, mf)
			return
		}
		*configs++
		entry := entryByName[name]
		if entry == nil || entry.FileInfo().IsDir() {
			mf.Incomplete = true
			mixins = append(mixins, mf)
			return
		}
		data, err := readZipEntry(entry)
		mf.Data = string(data)
		var cfg mixinConfig
		if err != nil || json.Unmarshal(data, &cfg) != nil {
			mf.Incomplete = true
		} else {
			mf.Refmap = readRefmap(cfg.Refmap, entryByName)
			mf.Classes, mf.UnreadClasses, mf.Warnings, mf.DeclaredClasses = resolveMixinClassesBudget(&cfg, entryByName, min(maxMixinBytesPerConfig, *budget))
			for _, cls := range mf.Classes {
				*budget -= len(cls.Bytes)
			}
			mf.Incomplete = len(mf.UnreadClasses) > 0 || len(mf.Warnings) > 0
		}
		mixins = append(mixins, mf)
	}
	// Registered configs need not follow any naming convention. Walk the ZIP
	// first for stable output, then retain missing registrations as incomplete.
	for _, f := range r.File {
		if env, ok := registrations[f.Name]; ok {
			addConfig(f.Name, env, true)
		}
	}
	var missing []string
	for name := range registrations {
		if !seen[name] {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	for _, name := range missing {
		addConfig(name, registrations[name], true)
	}
	for _, f := range r.File {
		name := strings.ToLower(f.Name)
		if (strings.HasPrefix(name, "mixins.") || strings.HasPrefix(name, "mixin.") ||
			strings.Contains(name, ".mixins.json") || strings.Contains(name, ".mixin.json")) &&
			strings.HasSuffix(name, ".json") && !f.FileInfo().IsDir() {
			addConfig(f.Name, "common", false)
		}
	}
	// Only loader-declared nested jars are inspected, never executed or extracted to disk.
	var nested []string
	if f := entryByName["fabric.mod.json"]; f != nil {
		if data, err := readZipEntry(f); err == nil {
			var metadata struct {
				Jars []struct {
					File string `json:"file"`
				} `json:"jars"`
			}
			if json.Unmarshal(data, &metadata) == nil {
				for _, jar := range metadata.Jars {
					nested = append(nested, jar.File)
				}
			}
		}
	}
	for _, name := range nested {
		entry := entryByName[name]
		if depth >= 2 || entry == nil || entry.UncompressedSize64 > uint64(max(0, *nestedBudget)) {
			mixins = append(mixins, MixinFile{Name: name + "!", Incomplete: true, Warnings: []string{"嵌套 JAR 缺失或超过深度 / 总字节预算"}})
			continue
		}
		data, err := readZipEntry(entry)
		if err != nil {
			mixins = append(mixins, MixinFile{Name: name + "!", Incomplete: true, Warnings: []string{err.Error()}})
			continue
		}
		*nestedBudget -= len(data)
		children := extractMixinsBounded(data, depth+1, budget, nestedBudget, configs)
		for i := range children {
			children[i].Name = name + "!" + children[i].Name
		}
		mixins = append(mixins, children...)
	}
	return mixins
}

// mixinRegistrations reads loader registrations without guessing from filenames.
// Unspecified, wildcard, or unknown environments are conservatively common.
func mixinRegistrations(entries map[string]*zip.File) map[string]string {
	registrations := make(map[string]string)
	add := func(name, environment string) {
		name = strings.TrimSpace(name)
		if name == "" {
			return
		}
		if environment != "client" && environment != "server" {
			environment = "common"
		}
		if previous, ok := registrations[name]; ok && previous != environment {
			environment = "common"
		}
		registrations[name] = environment
	}
	if f := entries["fabric.mod.json"]; f != nil {
		if data, err := readZipEntry(f); err == nil {
			var metadata struct {
				Mixins []json.RawMessage `json:"mixins"`
			}
			if json.Unmarshal(data, &metadata) == nil {
				for _, raw := range metadata.Mixins {
					var name string
					if json.Unmarshal(raw, &name) == nil {
						add(name, "common")
						continue
					}
					var registration struct {
						Config      string `json:"config"`
						Environment string `json:"environment"`
					}
					if json.Unmarshal(raw, &registration) == nil {
						add(registration.Config, registration.Environment)
					}
				}
			}
		}
	}
	if f := entries["META-INF/MANIFEST.MF"]; f != nil {
		if data, err := readZipEntry(f); err == nil {
			// Manifest continuation lines concatenate without introducing spaces.
			var logical []string
			for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
				if strings.HasPrefix(line, " ") && len(logical) > 0 {
					logical[len(logical)-1] += line[1:]
				} else {
					logical = append(logical, line)
				}
			}
			for _, line := range logical {
				key, value, ok := strings.Cut(line, ":")
				if ok && strings.EqualFold(key, "MixinConfigs") {
					for _, name := range strings.Split(value, ",") {
						add(name, "common")
					}
				}
			}
		}
	}
	for _, name := range []string{"META-INF/neoforge.mods.toml", "META-INF/mods.toml"} {
		if f := entries[name]; f != nil {
			if data, err := readZipEntry(f); err == nil {
				var metadata struct {
					Mixins []struct {
						Config string `toml:"config"`
					} `toml:"mixins"`
				}
				if toml.Unmarshal(data, &metadata) == nil {
					for _, m := range metadata.Mixins {
						add(m.Config, "common")
					}
				}
			}
		}
	}
	if f := entries["quilt.mod.json"]; f != nil {
		if data, err := readZipEntry(f); err == nil {
			var metadata struct {
				Mixin json.RawMessage `json:"mixin"`
			}
			if json.Unmarshal(data, &metadata) == nil {
				var name string
				var names []string
				if json.Unmarshal(metadata.Mixin, &name) == nil {
					add(name, "common")
				} else if json.Unmarshal(metadata.Mixin, &names) == nil {
					for _, name := range names {
						add(name, "common")
					}
				}
			}
		}
	}
	return registrations
}

// readRefmap reads the optional refmap JSON named by a mixin config's "refmap"
// field from the jar. Returns nil if absent — the mixin judgement then falls
// back to bytecode-only signals.
func readRefmap(refmapName string, entryByName map[string]*zip.File) []byte {
	if refmapName == "" {
		return nil
	}
	entry, ok := entryByName[refmapName]
	if !ok || entry.FileInfo().IsDir() {
		return nil
	}
	b, err := readZipEntry(entry)
	if err != nil {
		return nil
	}
	return b
}

// maxMixinClassesPerConfig caps how many mixin classes are read per config,
// guarding against pathological configs that point at a huge class set.
const maxMixinClassesPerConfig = 1024

// resolveMixinClasses reads the bytecode of the mixin classes named in a config
// (mixins/server/client arrays, resolved against the config's package prefix).
func resolveMixinClasses(cfg *mixinConfig, entryByName map[string]*zip.File) []MixinClass {
	classes, _ := resolveMixinClassesState(cfg, entryByName)
	return classes
}

// resolveMixinClassesState preserves group membership and reports lost evidence.
func resolveMixinClassesState(cfg *mixinConfig, entryByName map[string]*zip.File) ([]MixinClass, bool) {
	classes, unread, warnings, _ := resolveMixinClassesDetailed(cfg, entryByName)
	return classes, len(unread) > 0 || len(warnings) > 0
}

func resolveMixinClassesDetailed(cfg *mixinConfig, entryByName map[string]*zip.File) ([]MixinClass, []string, []string, int) {
	return resolveMixinClassesBudget(cfg, entryByName, maxMixinBytesPerConfig)
}

func resolveMixinClassesBudget(cfg *mixinConfig, entryByName map[string]*zip.File, byteBudget int) ([]MixinClass, []string, []string, int) {
	prefix := ""
	if cfg.Package != "" {
		prefix = strings.ReplaceAll(cfg.Package, ".", "/") + "/"
	}
	var classes []MixinClass
	var unread, warnings []string
	bytesRead := 0
	// Resolve all group assignments before applying the read limit: a duplicate
	// in a later group must still downgrade an already-read class to common.
	var names []string
	sides := make(map[string]string)
	for _, group := range []struct {
		side  string
		names []string
	}{
		{"common", cfg.Mixins}, {"server", cfg.Server}, {"client", cfg.Client},
	} {
		for _, cls := range group.names {
			if cls == "" {
				warnings = append(warnings, "配置包含空 class 名称")
				continue
			}
			internal := prefix + strings.ReplaceAll(cls, ".", "/") + ".class"
			if previous, ok := sides[internal]; ok {
				if previous != group.side {
					sides[internal] = "common"
				}
			} else {
				names = append(names, internal)
				sides[internal] = group.side
			}
		}
	}
	for i, internal := range names {
		if i >= maxMixinClassesPerConfig || bytesRead >= byteBudget {
			unread = append(unread, internal)
			continue
		}
		entry := entryByName[internal]
		if entry == nil || entry.FileInfo().IsDir() {
			unread = append(unread, internal)
			continue
		}
		if entry.UncompressedSize64 > uint64(byteBudget-bytesRead) {
			unread = append(unread, internal)
			continue
		}
		b, err := readZipEntry(entry)
		if err != nil {
			unread = append(unread, internal)
			continue
		}
		classes = append(classes, MixinClass{Name: internal, Side: sides[internal], Bytes: b})
		bytesRead += len(b)
	}
	if len(unread) > 0 {
		warnings = append(warnings, "部分 class 缺失、读取失败或超过资源预算")
	}
	return classes, unread, warnings, len(names)
}
