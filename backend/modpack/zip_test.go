package modpack

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"dex/backend/modpack/platform"
)

const mmcTestManifest = `{"formatVersion":1,"components":[{"uid":"net.minecraft","version":"1.20.1"},{"uid":"net.minecraftforge","version":"47.3.0"}]}`

func testArchive(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	w := zip.NewWriter(&buffer)
	for name, data := range files {
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte(data)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func TestPreviewPlatform(t *testing.T) {
	const curse = `{"minecraft":{"version":"1.20.1"}}`
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"CurseForge", map[string]string{"manifest.json": curse}, "curseforge"},
		{"MCBBS with compatibility manifest", map[string]string{"manifest.json": curse, "mcbbs.packmeta": `{}`}, "mcbbs"},
		{"MCBBS legacy", map[string]string{"manifest.json": `{"addons":[{"id":"game"}]}`}, "mcbbs"},
		{"Modrinth", map[string]string{"modrinth.index.json": `{}`}, "modrinth"},
		{"PCL", map[string]string{"modpack.mrpack": "nested pack"}, "modrinth"},
		{"MultiMC", map[string]string{"mmc-pack.json": mmcTestManifest}, "multimc"},
		{"wrapped instance", map[string]string{"实例/mmc-pack.json": mmcTestManifest}, "multimc"},
		{"multiple instances", map[string]string{"a/mmc-pack.json": `{}`, "b/mmc-pack.json": `{}`}, ""},
		{"unrelated zip", map[string]string{"manifest.json": `{"name":"other"}`, "docs/example/mmc-pack.json": `{}`}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := testArchive(t, tc.files)
			r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
			if err != nil {
				t.Fatal(err)
			}
			if got := PreviewPlatform(r); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMultiMCArchive(t *testing.T) {
	for _, root := range []string{"", "My Pack/"} {
		for _, game := range []string{".minecraft/", "minecraft/"} {
			t.Run(root+game, func(t *testing.T) {
				data := testArchive(t, map[string]string{
					root + "mmc-pack.json":                        mmcTestManifest,
					root + "instance.cfg":                         "launcher settings",
					root + game + "mods/example.jar":              "mod",
					root + game + "config/example.toml":           "config",
					root + game + "kubejs/server_scripts/test.js": "script",
					root + game + "options.txt":                   "client settings",
					root + game + "config/../servers.dat":         "client servers",
					root + game + "resourcepacks/client.zip":      "client assets",
				})
				info, err := ProcessZipEntries(data)
				if err != nil {
					t.Fatal(err)
				}
				if info.ManifestType != "mmc-pack.json" || info.archiveRoot != root {
					t.Fatalf("unexpected archive info: %+v", info)
				}
				plat := platform.NewPlatform(platform.WhatPlatform(info.ManifestType))
				if _, err := plat.GetInfo(info.ManifestData); err != nil {
					t.Fatal(err)
				}
				dir := t.TempDir()
				progress := 0
				if err := UnzipOverrides(data, "test", dir, func(p UnzipProgress) { progress = p.Current }); err != nil {
					t.Fatal(err)
				}
				if progress != info.FileCount {
					t.Fatalf("incomplete progress: %d", progress)
				}
				out := filepath.Join(dir, "instance", "test")
				for _, name := range []string{"mods/example.jar", "config/example.toml", "kubejs/server_scripts/test.js"} {
					if _, err := os.Stat(filepath.Join(out, name)); err != nil {
						t.Fatal(err)
					}
				}
				for _, name := range []string{"mmc-pack.json", "instance.cfg", "options.txt", "servers.dat", "resourcepacks"} {
					if _, err := os.Stat(filepath.Join(out, name)); !os.IsNotExist(err) {
						t.Fatalf("unexpected extracted file %s: %v", name, err)
					}
				}
				// Re-extraction must preserve user changes.
				file := filepath.Join(out, "config", "example.toml")
				if err := os.WriteFile(file, []byte("edited"), 0644); err != nil {
					t.Fatal(err)
				}
				if err := UnzipOverrides(data, "test", dir, nil); err != nil {
					t.Fatal(err)
				}
				got, err := os.ReadFile(file)
				if err != nil || string(got) != "edited" {
					t.Fatalf("overwrote user file: %q, %v", got, err)
				}
			})
		}
	}
}

func TestMultiMCRejectAmbiguousOrMissingLayout(t *testing.T) {
	for _, files := range []map[string]string{
		{"one/mmc-pack.json": mmcTestManifest, "two/mmc-pack.json": mmcTestManifest},
		{"mmc-pack.json": mmcTestManifest},
		{"mmc-pack.json": mmcTestManifest, ".minecraft/mods/a.jar": "a", "minecraft/mods/b.jar": "b"},
	} {
		data := testArchive(t, files)
		if _, err := ProcessZipEntries(data); err != nil {
			continue
		}
		if err := UnzipOverrides(data, "test", t.TempDir(), nil); err == nil {
			t.Fatal("accepted invalid layout")
		}
	}
}

func TestOverridesRejectUnsafePaths(t *testing.T) {
	for _, prefix := range []string{"overrides/", ".minecraft/"} {
		for _, unsafe := range []string{"../escaped.txt", "../../escaped.txt", "/absolute.txt", `C:/escaped.txt`, `mods\..\..\escaped.txt`} {
			t.Run(prefix+unsafe, func(t *testing.T) {
				data := testArchive(t, map[string]string{"mmc-pack.json": mmcTestManifest, prefix + unsafe: "bad"})
				if prefix == "overrides/" {
					data = testArchive(t, map[string]string{prefix + unsafe: "bad"})
				}
				if err := UnzipOverrides(data, "test", t.TempDir(), nil); err == nil {
					t.Fatal("accepted unsafe path")
				}
			})
		}
	}
}

func TestExistingPackFormats(t *testing.T) {
	for _, manifest := range []string{"manifest.json", "modrinth.index.json"} {
		data := testArchive(t, map[string]string{manifest: `{}`, "overrides/config/test.txt": "config"})
		info, err := ProcessZipEntries(data)
		if err != nil || info.ManifestType != manifest {
			t.Fatalf("manifest regression: %+v, %v", info, err)
		}
		dir := t.TempDir()
		if err := UnzipOverrides(data, "test", dir, nil); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(dir, "instance", "test", "config", "test.txt")); err != nil {
			t.Fatal(err)
		}
	}
}
