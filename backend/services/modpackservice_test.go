package services

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestPreviewVersionDirectory(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "Display name")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(directory, "Display name.json")
	data := `{"patches":[{"id":"game","version":"26.4"},{"id":"neoforge","version":"26.4.0.25-beta"}]}`
	if err := os.WriteFile(file, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	preview := NewModpackService().PreviewModpack(directory)
	if !preview.Directory || preview.Name != "Display name" || preview.Minecraft != "26.4" || preview.Loader != "neoforge" || preview.LoaderVersion != "26.4.0.25-beta" || preview.Error != "" || preview.Size != -1 {
		t.Fatalf("unexpected preview: %+v", preview)
	}
}

func TestPreviewInvalidDirectory(t *testing.T) {
	preview := NewModpackService().PreviewModpack(t.TempDir())
	if !preview.Directory || preview.Error == "" {
		t.Fatalf("invalid directory accepted: %+v", preview)
	}
}

func TestPreviewArchivePreserved(t *testing.T) {
	for _, tc := range []struct{ extension, manifest, content, platform string }{
		{".zip", "manifest.json", `{"minecraft":{"version":"1.20.1"}}`, "curseforge"},
		{".mrpack", "modrinth.index.json", `{}`, "modrinth"},
	} {
		t.Run(tc.extension, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "pack"+tc.extension)
			file, err := os.Create(path)
			if err != nil {
				t.Fatal(err)
			}
			writer := zip.NewWriter(file)
			entry, err := writer.Create(tc.manifest)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := entry.Write([]byte(tc.content)); err != nil {
				t.Fatal(err)
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			if err := file.Close(); err != nil {
				t.Fatal(err)
			}
			preview := NewModpackService().PreviewModpack(path)
			if preview.Directory || preview.Error != "" || preview.Platform != tc.platform || preview.Size <= 0 {
				t.Fatalf("archive preview changed: %+v", preview)
			}
		})
	}
}
