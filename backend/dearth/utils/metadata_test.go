package utils

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"dex/backend/dearth/types"
)

func TestExtractModIDsUsesLoaderMetadata(t *testing.T) {
	infos := []types.InfoFile{
		{Name: "fabric.mod.json", Data: `{"id":"fabric_example"}`},
		{Name: "quilt.mod.json", Data: `{"quilt_loader":{"id":"quilt_example"}}`},
		{Name: "neoforge.mods.toml", Data: "[[mods]]\nmodId='first'\n[[mods]]\nmodId='second'\n[[dependencies.first]]\nmodId='minecraft'\n"},
	}
	want := []string{"fabric_example", "quilt_example", "first", "second"}
	if got := ExtractModIDsFromInfos(infos); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestExtractModIDsFromJar(t *testing.T) {
	data := mixinTestJar(t, map[string][]byte{"fabric.mod.json": []byte(`{"id":"example"}`), "modrinth.json": []byte(`{"project_id":"not_a_mod_id"}`)})
	path := filepath.Join(t.TempDir(), "example.jar")
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
	if got := ExtractModIDs(path); !reflect.DeepEqual(got, []string{"example"}) {
		t.Fatalf("%v", got)
	}
}
