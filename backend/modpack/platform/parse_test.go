package platform

import (
	"encoding/json"
	"testing"
)

func TestParsedPackRetainsManifestSnapshot(t *testing.T) {
	for _, test := range []struct {
		platform XPlatform
		data     string
	}{
		{NewModrinth(), `{"dependencies":{"minecraft":"1.21.1","fabric-loader":"0.16.0"},"files":[]}`},
		{NewCurseForge(), `{"minecraft":{"version":"1.21.1","modLoaders":[{"id":"forge-52.0.0"}]},"files":[]}`},
	} {
		var manifest map[string]any
		if err := json.Unmarshal([]byte(test.data), &manifest); err != nil {
			t.Fatal(err)
		}
		parsed, err := ParsePack(test.platform, manifest)
		if err != nil || parsed.Info.Minecraft != "1.21.1" || parsed.Info.Loader == "" {
			t.Fatalf("%+v %v", parsed, err)
		}
		// A typed parse is retained; the download does not re-parse this map.
		manifest["files"] = make(chan int)
		if err := parsed.Download(t.TempDir(), nil); err != nil {
			t.Fatal(err)
		}
	}
}
