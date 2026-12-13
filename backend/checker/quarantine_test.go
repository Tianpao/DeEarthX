package checker

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMoveFilesReportsActualOutcomes(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "client.jar")
	target := filepath.Join(root, ".clientmod")
	if err := os.WriteFile(source, []byte("new"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(target, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "client.jar"), []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	// Manual isolation refuses the conflict; automatic isolation keeps overwrite.
	if _, err := NewModCheckService().MoveInspectedMods(root, []string{"client.jar"}); err == nil {
		t.Fatal("manual move overwrote conflict")
	}
	result, files := NewFileOperator(target).MoveFiles([]string{source, filepath.Join(root, "missing.jar")})
	if result.Success != 1 || result.Skipped != 1 || result.Error != 0 || len(files) != 2 || files[0].Status != "success" || files[1].Status != "skipped" {
		t.Fatalf("%+v %+v", result, files)
	}
	data, err := os.ReadFile(filepath.Join(target, "client.jar"))
	if err != nil || string(data) != "new" {
		t.Fatalf("%q %v", data, err)
	}
	if err := os.WriteFile(source, []byte("again"), 0644); err != nil {
		t.Fatal(err)
	}
	blocked := filepath.Join(root, "blocked")
	if err := os.WriteFile(blocked, nil, 0644); err != nil {
		t.Fatal(err)
	}
	result, files = NewFileOperator(blocked).MoveFiles([]string{source})
	if result.Error != 1 || len(files) != 1 || files[0].Err == nil || files[0].Status != "error" {
		t.Fatalf("%+v %+v", result, files)
	}
}
