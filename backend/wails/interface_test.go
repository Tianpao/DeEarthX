package wails

import (
	"encoding/json"
	"reflect"
	"sort"
	"testing"

	"dex/backend/checker/platform"
)

func TestFrontendMethodWhitelist(t *testing.T) {
	for _, test := range []struct {
		service any
		methods []string
	}{
		{&ConfigService{}, []string{"GetConfig", "GetConfigValue", "HasJava", "LoadConfig", "SaveConfig", "UpdateConfig"}},
		{&DownloadService{}, []string{"FetchFabricVersions", "FetchForgePromos", "FetchForgeVersions", "FetchMcVersions", "FetchNeoForgeVersions", "FetchServerBuilds", "FetchServerVersions", "OpenInstallFolder", "StartInstall"}},
		{&ModCheckService{}, []string{"CheckMods", "InspectMixins", "MoveInspectedMods"}},
		{&ModpackService{}, []string{"PreviewModpack", "ProcessModpack", "ProcessModpackFromPath"}},
		{&TemplateService{}, []string{"CreateTemplate", "DeleteTemplate", "GetTemplates", "OpenTemplateFolder", "UpdateTemplate"}},
		{&Galaxy{}, []string{"ExtractModIDs", "SubmitModIDs"}},
		{&SponsorService{}, []string{"SponsorAd"}},
	} {
		typeOf := reflect.TypeOf(test.service)
		var got []string
		for i := 0; i < typeOf.NumMethod(); i++ {
			got = append(got, typeOf.Method(i).Name)
		}
		sort.Strings(got)
		if !reflect.DeepEqual(got, test.methods) {
			t.Errorf("%v: %v, want %v", typeOf, got, test.methods)
		}
	}
}

func TestMixinJSONFieldCompatibility(t *testing.T) {
	data, err := json.Marshal(platform.MixinClassInspection{})
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"targets", "clientReferences", "remapDisabled", "pseudo"} {
		if _, ok := fields[field]; !ok {
			t.Errorf("missing JSON field %s in %s", field, data)
		}
	}
}
