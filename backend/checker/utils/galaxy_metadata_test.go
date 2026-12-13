package utils

import (
	"reflect"
	"testing"
)

func TestGalaxyCheckParserKeepsHistoricalScope(t *testing.T) {
	infos := []InfoFile{
		{Name: "fabric.mod.json", Data: `{"id":"fabric"}`},
		{Name: "mods.toml", Data: "[[mods]]\nmodId='toml'"},
		{Name: "quilt.mod.json", Data: `{"quilt_loader":{"id":"quilt"}}`},
		{Name: "modrinth.json", Data: `{"project_id":"not-loader"}`},
		{Name: "legacy.json", Data: `{"mods":[{"modId":"first"},{"modId":"second"}]}`},
	}
	if got := ExtractGalaxyCheckIDs(infos); !reflect.DeepEqual(got, []string{"fabric", "first"}) {
		t.Fatal(got)
	}
}
