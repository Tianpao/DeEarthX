package modpack

import (
	"os"
	"path/filepath"
	"testing"

	"dex/backend/modpack/platform"
	"dex/backend/utils"
)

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
	root := t.TempDir()
	utils.SetAppDir(root)
	t.Cleanup(func() { utils.SetAppDir("") })
	source := filepath.Join(t.TempDir(), "local-instance")
	// This old MC version skips network-based filtering; selected templates skip installers.
	writeVersionFile(t, source, "local-instance.json", `{"patches":[{"id":"game","version":"1.12.2"},{"id":"forge","version":"14.23.5.2860"}]}`)
	writeVersionFile(t, source, "mods/local.jar", "local mod")
	writeVersionFile(t, root, "templates/selected/data/template.txt", "selected template")
	info, err := platform.ReadMCInstance(source)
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
