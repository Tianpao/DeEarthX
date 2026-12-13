package platform

import (
	"strings"
	"testing"
)

func TestInstallScriptModes(t *testing.T) {
	for _, standalone := range []bool{false, true} {
		for _, loader := range []string{"forge", "neoforge", "fabric", "fabric-loader"} {
			scripts := InstallScripts(loader, "1.16.4", "test", "java", standalone)
			files := map[string]string{}
			for _, script := range scripts {
				if script.Mode != 0644 {
					t.Fatalf("%s mode %v", script.Name, script.Mode)
				}
				files[script.Name] = script.Content
			}
			if strings.HasPrefix(loader, "fabric") {
				want := "@echo off\njava -jar fabric-server-launch.jar\n"
				if standalone {
					want += "pause\n"
				}
				if files["run.bat"] != want || len(files) != 4 {
					t.Fatalf("fabric standalone=%v: %v", standalone, files)
				}
				first := "run.bat"
				if standalone {
					first = "install.bat"
				}
				if scripts[0].Name != first {
					t.Fatal("script write order changed")
				}
			} else if standalone {
				if files["install_forge.bat"] == "" || files["run.sh"] == "" {
					t.Fatal(files)
				}
				if loader == "neoforge" && files["install_china.bat"] != "" {
					t.Fatal("Forge mirror command would overwrite NeoForge bootstrapper")
				}
				if loader == "forge" && !strings.Contains(files["install_china.bat"], "--mirror https://bmclapi2.bangbang93.com/maven/") {
					t.Fatal(files)
				}
			} else if len(files) != 2 || !strings.Contains(files["install.bat"], "Install Successfully,Enter Some Key to Exit!") {
				t.Fatal(files)
			}
		}
	}
	for _, script := range InstallScripts("forge", "1.16.5", "test", "java", true) {
		if script.Name == "run.sh" {
			t.Fatal("modern Forge generated legacy run.sh")
		}
	}
}
