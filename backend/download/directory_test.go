package download

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"dex/backend/platform"
	"dex/backend/utils"
)

func writeVersionFile(t *testing.T, directory, relative, data string) {
	t.Helper()
	path := filepath.Join(directory, relative)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReadVersionDirectory(t *testing.T) {
	for _, loader := range []string{"forge", "fabric", "neoforge"} {
		t.Run(loader, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "not-a-version")
			writeVersionFile(t, dir, "not-a-version.json", fmt.Sprintf(`{"inheritsFrom":"wrong","minecraft":"wrong","patches":[{"id":"unknown","version":"wrong"},{"id":"%s","version":"loader-beta"},{"id":"game","version":"26.4"}]}`, loader))
			writeVersionFile(t, dir, "mmc-pack.json", "invalid JSON must not be read")
			info, err := ReadVersionDirectory(dir + string(filepath.Separator))
			want := &platform.ModpackInfo{Minecraft: "26.4", Loader: loader, LoaderVersion: "loader-beta"}
			if err != nil || !reflect.DeepEqual(info, want) {
				t.Fatalf("got %+v, %v; want %+v", info, err, want)
			}
		})
	}
}

func TestReadVersionDirectoryRejectInvalid(t *testing.T) {
	for _, data := range []string{
		`{`, `{}`, `{"inheritsFrom":"1.20.1"}`,
		`{"patches":[{"id":"game","version":"1.20.1"}]}`,
		`{"patches":[{"id":"fabric","version":"0.20.1"}]}`,
		`{"patches":[{"id":"game","version":"1.20.1"},{"id":"fabric","version":" "}]}`,
		`{"patches":[{"id":"game","version":"1.20.1"},{"id":"game","version":"26.1"},{"id":"fabric","version":"0.20.1"}]}`,
		`{"patches":[{"id":"game","version":"1.20.1"},{"id":"forge","version":"47"},{"id":"fabric","version":"0.20.1"}]}`,
	} {
		t.Run(data, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "1.20.1-Forge")
			writeVersionFile(t, dir, "1.20.1-Forge.json", data)
			if _, err := ReadVersionDirectory(dir); err == nil {
				t.Fatal("accepted invalid patches or guessed from directory name")
			}
		})
	}
	dir := t.TempDir()
	writeVersionFile(t, dir, "other.json", `{"patches":[{"id":"game","version":"26.1"},{"id":"fabric","version":"0.20.1"}]}`)
	if _, err := ReadVersionDirectory(dir); err == nil {
		t.Fatal("accepted JSON with a different name")
	}
}

func snapshotVersionDirectory(t *testing.T, directory string) map[string][32]byte {
	t.Helper()
	result := map[string][32]byte{}
	err := filepath.WalkDir(directory, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Type().IsRegular() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			relative, _ := filepath.Rel(directory, path)
			result[relative] = sha256.Sum256(data)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestCopyVersionDirectory(t *testing.T) {
	source := filepath.Join(t.TempDir(), "测试实例")
	kept := []string{"mods/example.jar", "config/example.json", "kubejs/server_scripts/test.js", "defaultconfigs/test.toml"}
	skipped := []string{"测试实例.json", "测试实例.jar", ".hmcl/settings.json", "options.txt", "shaderpacks/client.zip", "essential/settings.json", "resourcepacks/client.zip", "PCL/settings.json", "CustomSkinLoader/config.json", "servers.dat"}
	for _, name := range append(kept, skipped...) {
		writeVersionFile(t, source, name, name)
	}
	before := snapshotVersionDirectory(t, source)
	target := filepath.Join(t.TempDir(), "output")
	var progress UnzipProgress
	if err := CopyVersionDirectory(source, target, func(p UnzipProgress) { progress = p }); err != nil {
		t.Fatal(err)
	}
	if progress.Total == 0 || progress.Current != progress.Total {
		t.Fatalf("incomplete progress: %+v", progress)
	}
	for _, name := range kept {
		data, err := os.ReadFile(filepath.Join(target, name))
		if err != nil || string(data) != name {
			t.Fatalf("missing copied file %s: %q, %v", name, data, err)
		}
	}
	for _, name := range skipped {
		if _, err := os.Stat(filepath.Join(target, name)); !os.IsNotExist(err) {
			t.Fatalf("copied excluded file %s: %v", name, err)
		}
	}
	writeVersionFile(t, target, kept[0], "existing")
	if err := CopyVersionDirectory(source, target, nil); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(target, kept[0]))
	if string(data) != "existing" {
		t.Fatal("overwrote existing target")
	}
	if !reflect.DeepEqual(before, snapshotVersionDirectory(t, source)) {
		t.Fatal("modified source directory")
	}
}

func TestCopyVersionDirectoryRejectOverlap(t *testing.T) {
	source := t.TempDir()
	for _, target := range []string{source, filepath.Join(source, "child"), filepath.Dir(source)} {
		if err := CopyVersionDirectory(source, target, nil); err == nil {
			t.Fatalf("accepted overlapping destination %s", target)
		}
	}
}

func TestCopyVersionDirectorySkipsSourceLinks(t *testing.T) {
	source := t.TempDir()
	outside := t.TempDir()
	writeVersionFile(t, source, "config/local.txt", "local")
	writeVersionFile(t, outside, "private.txt", "outside")
	if err := os.Symlink(outside, filepath.Join(source, "linked")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	target := filepath.Join(t.TempDir(), "output")
	if err := CopyVersionDirectory(source, target, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(target, "linked")); !os.IsNotExist(err) {
		t.Fatalf("copied source link: %v", err)
	}
}

func TestCopyVersionDirectoryCannotEscapeThroughTargetLink(t *testing.T) {
	source, target, outside := t.TempDir(), t.TempDir(), t.TempDir()
	writeVersionFile(t, source, "config/new.txt", "source")
	if err := os.Symlink(outside, filepath.Join(target, "config")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if err := CopyVersionDirectory(source, target, nil); err == nil {
		t.Fatal("accepted escaping output link")
	}
	if _, err := os.Stat(filepath.Join(outside, "new.txt")); !os.IsNotExist(err) {
		t.Fatalf("wrote outside target: %v", err)
	}
}

func TestProcessInvalidDirectoryDoesNotCreateInstance(t *testing.T) {
	root := t.TempDir()
	utils.SetAppDir(root)
	t.Cleanup(func() { utils.SetAppDir("") })
	if _, err := NewModpackService().ProcessModpackFromPath(t.TempDir(), "upload", "0"); err == nil {
		t.Fatal("accepted directory without same-named version JSON")
	}
	if _, err := os.Stat(filepath.Join(root, "instance")); !os.IsNotExist(err) {
		t.Fatalf("created output before validating source: %v", err)
	}
}

func TestDirectoryPipelineUsesExistingTemplate(t *testing.T) {
	previous := utils.GlobalConfig
	utils.NewConfigService()
	t.Cleanup(func() { utils.GlobalConfig = previous })
	root := t.TempDir()
	utils.SetAppDir(root)
	t.Cleanup(func() { utils.SetAppDir("") })
	source := filepath.Join(t.TempDir(), "local-instance")
	// This old MC version skips network-based filtering; selected templates skip installers.
	writeVersionFile(t, source, "local-instance.json", `{"patches":[{"id":"game","version":"1.12.2"},{"id":"forge","version":"14.23.5.2860"}]}`)
	writeVersionFile(t, source, "mods/local.jar", "local mod")
	writeVersionFile(t, root, "templates/selected/data/template.txt", "selected template")
	info, err := ReadVersionDirectory(source)
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "instance", "local-instance")
	NewModpackService().runPipeline(nil, source, ModeServer, "local-instance", target, "selected", info)
	for _, name := range []string{"mods/local.jar", "template.txt"} {
		if _, err := os.Stat(filepath.Join(target, name)); err != nil {
			t.Fatal(err)
		}
	}
}

// Opt-in integration test: read real instances and copy only into test temp dirs.
func TestRealVersionDirectories(t *testing.T) {
	root := os.Getenv("DEEARTHX_TEST_VERSIONS")
	if root == "" {
		t.Skip("set DEEARTHX_TEST_VERSIONS to verify the three local instances")
	}
	for _, tc := range []struct{ name, minecraft, loader, version string }{
		{"1.20.1-Forge", "1.20.1", "forge", "47.4.29"},
		{"26.1-Fabric", "26.1", "fabric", "0.20.1"},
		{"26.4-NeoForge", "26.4", "neoforge", "26.4.0.25-beta"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := filepath.Join(root, tc.name)
			before := snapshotVersionDirectory(t, source)
			info, err := ReadVersionDirectory(source)
			want := &platform.ModpackInfo{Minecraft: tc.minecraft, Loader: tc.loader, LoaderVersion: tc.version}
			if err != nil || !reflect.DeepEqual(info, want) {
				t.Fatalf("got %+v, %v; want %+v", info, err, want)
			}
			data, _ := os.ReadFile(filepath.Join(source, tc.name+".json"))
			var raw map[string]any
			if err := json.Unmarshal(data, &raw); err != nil {
				t.Fatal(err)
			}
			if _, exists := raw["inheritsFrom"]; exists {
				t.Fatal("fixture unexpectedly contains inheritsFrom")
			}
			target := filepath.Join(t.TempDir(), tc.name)
			if err := CopyVersionDirectory(source, target, nil); err != nil {
				t.Fatal(err)
			}
			wantFiles := map[string][32]byte{}
			for relative, hash := range before {
				if !skipVersionEntry(relative, tc.name) {
					wantFiles[relative] = hash
				}
			}
			if !reflect.DeepEqual(wantFiles, snapshotVersionDirectory(t, target)) {
				t.Fatal("copied files do not match filtered source")
			}
			if !reflect.DeepEqual(before, snapshotVersionDirectory(t, source)) {
				t.Fatal("modified actual source directory")
			}
			t.Logf("Minecraft %s, %s %s; copied %d files; source hashes unchanged", info.Minecraft, info.Loader, info.LoaderVersion, len(wantFiles))
		})
	}
}
