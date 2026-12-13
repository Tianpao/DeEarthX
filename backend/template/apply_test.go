package template

import (
	"os"
	"path/filepath"
	"testing"

	"dex/backend/utils"
)

func TestTemplateValidation(t *testing.T) {
	utils.SetAppDir(t.TempDir())
	t.Cleanup(func() { utils.SetAppDir("") })
	for _, id := range []string{"..", ".", "../escape", "a/b", "a\\b", "C:escape", "missing"} {
		if _, err := TemplateDataPath(id); err == nil {
			t.Errorf("accepted %q", id)
		}
	}
	for _, id := range []string{"", "0"} {
		if _, err := TemplateDataPath(id); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTemplateRejectsSymlink(t *testing.T) {
	root := t.TempDir()
	utils.SetAppDir(root)
	t.Cleanup(func() { utils.SetAppDir("") })
	source := filepath.Join(root, "templates", "linked", "data")
	if err := os.MkdirAll(source, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(source, "escape")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if err := Apply("linked", filepath.Join(root, "output")); err == nil {
		t.Fatal("accepted linked source")
	}
}
