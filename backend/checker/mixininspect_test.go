package checker

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestInspectAndMoveMods(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "example.jar")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	entry, _ := w.Create("empty.mixins.json")
	entry.Write([]byte("{}"))
	w.Close()
	f.Close()
	before, _ := os.ReadFile(path)
	s := NewModCheckService()
	mods, err := s.InspectMixins(root)
	if err != nil || len(mods) != 1 || len(mods[0].Details) != 1 {
		t.Fatalf("%+v %v", mods, err)
	}
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Fatal("inspection changed jar")
	}
	if _, err := os.Stat(filepath.Join(root, ".clientmod")); !os.IsNotExist(err) {
		t.Fatal("inspection created move folder")
	}
	if _, err := s.MoveInspectedMods(root, []string{"../example.jar"}); err == nil {
		t.Fatal("accepted traversal")
	}
	result, err := s.MoveInspectedMods(root, []string{"example.jar"})
	if err != nil || result.Success != 1 {
		t.Fatalf("%+v %v", result, err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("source not moved")
	}
	moved, _ := os.ReadFile(filepath.Join(root, ".clientmod", "example.jar"))
	if string(moved) != string(before) {
		t.Fatal("moved bytes changed")
	}
	os.WriteFile(path, before, 0644)
	if _, err := s.MoveInspectedMods(root, []string{"example.jar"}); err == nil {
		t.Fatal("overwrote existing target")
	}
}
func TestInspectMissingFolderDoesNotCreate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing")
	if _, err := NewModCheckService().InspectMixins(path); err == nil {
		t.Fatal("accepted missing folder")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("created missing folder")
	}
}
