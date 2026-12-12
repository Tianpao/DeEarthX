package platform

import "testing"

func TestMultiMCGetInfo(t *testing.T) {
	for _, tt := range []struct{ uid, version, loader, want string }{
		{"net.minecraftforge", "47.3.0", "forge", "47.3.0"},
		{"net.minecraftforge", "1.20.1-47.3.0", "forge", "47.3.0"},
		{"net.neoforged", "21.1.1", "neoforge", "21.1.1"},
		{"net.fabricmc.fabric-loader", "0.16.10", "fabric-loader", "0.16.10"},
	} {
		t.Run(tt.uid+tt.version, func(t *testing.T) {
			manifest := map[string]any{"formatVersion": 1, "components": []any{
				map[string]any{"uid": "org.lwjgl3", "version": "3.3.3"},
				map[string]any{"uid": tt.uid, "version": tt.version},
				map[string]any{"uid": "net.minecraft", "version": "1.20.1"},
				map[string]any{"uid": "net.fabricmc.intermediary", "version": "1.20.1"},
			}}
			plat := NewPlatform(WhatPlatform("mmc-pack.json"))
			if plat == nil {
				t.Fatal("MultiMC platform not registered")
			}
			info, err := plat.GetInfo(manifest)
			if err != nil {
				t.Fatal(err)
			}
			if info.Minecraft != "1.20.1" || info.Loader != tt.loader || info.LoaderVersion != tt.want {
				t.Fatalf("unexpected info: %+v", info)
			}
			if err := plat.DownloadFile(manifest, t.TempDir(), func(int, int, string) { t.Fatal("unexpected download") }); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestMultiMCRejectInvalidManifest(t *testing.T) {
	for _, raw := range []string{
		`{}`,
		`{"formatVersion":2,"components":[]}`,
		`{"formatVersion":1,"components":"invalid"}`,
		`{"formatVersion":1,"components":[{"uid":"net.minecraftforge","version":"47.3.0"}]}`,
		`{"formatVersion":1,"components":[{"uid":"net.minecraft","version":"1.20.1"}]}`,
		`{"formatVersion":1,"components":[{"uid":"net.minecraft","version":"1.20.1"},{"uid":"org.quiltmc.quilt-loader","version":"0.26.0"}]}`,
		`{"formatVersion":1,"components":[{"uid":"net.minecraft","version":"1.20.1"},{"uid":"net.minecraftforge","version":""}]}`,
		`{"formatVersion":1,"components":[{"uid":"net.minecraft","version":"1.20.1"},{"uid":"net.minecraftforge","version":"47.3.0"},{"uid":"net.fabricmc.fabric-loader","version":"0.16.10"}]}`,
		`{"formatVersion":1,"components":[{"uid":"net.minecraft","version":"1.20.1"},{"uid":"net.minecraft","version":"1.21.1"}]}`,
	} {
		t.Run(raw, func(t *testing.T) {
			manifest, err := ParseManifest([]byte(raw))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := (&MultiMC{}).GetInfo(manifest); err == nil {
				t.Fatal("accepted invalid manifest")
			}
		})
	}
}
