package modloader

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dex/backend/utils"
)

func TestNeoForgeMirrorScripts(t *testing.T) {
	previous := utils.GlobalConfig
	utils.NewConfigService()
	t.Cleanup(func() { utils.GlobalConfig = previous })
	dir := filepath.Join(t.TempDir(), "server with spaces")
	nf := NewNeoForge("1.21.1", "21.1.268", dir)
	if err := nf.WriteChinaScripts(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(neoForgeBootstrapperPath)))
	if err != nil || !bytes.Equal(data, neoForgeBootstrapper) {
		t.Fatalf("embedded jar mismatch: %v", err)
	}
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"com/bangbang93/NeoForgeInstaller.class", "com/bangbang93/NeoForgeInstaller$1.class", "LICENSE"} {
		if _, err := r.Open(name); err != nil {
			t.Fatal(err)
		}
	}
	for _, tt := range []struct{ name, separator, cd string }{
		{"install_china.bat", ";", `cd /d "%~dp0"`},
		{"install_china.sh", ":", `$(dirname -- "$0")`},
	} {
		data, err := os.ReadFile(filepath.Join(dir, tt.name))
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{tt.cd, `java -cp ".dex/neoforge-install-bootstrapper.jar` + tt.separator + `forge-1.21.1-21.1.268-installer.jar"`, "com.bangbang93.NeoForgeInstaller --installServer"} {
			if !strings.Contains(string(data), want) {
				t.Fatalf("%s missing %q: %s", tt.name, want, data)
			}
		}
	}
}

// Opt-in real installer regression, never starts Minecraft or accepts EULA.
func TestNeoForgeMirrorLive(t *testing.T) {
	installer := os.Getenv("DEX_NEOFORGE_TEST_INSTALLER")
	if installer == "" {
		t.Skip("set DEX_NEOFORGE_TEST_INSTALLER to run real installation")
	}
	dir := t.TempDir()
	utils.NewConfigService()
	utils.GlobalConfig.UpdateConfig("mirror.bmclapi", true)
	defer utils.NewConfigService()
	data, err := os.ReadFile(installer)
	if err != nil {
		t.Fatal(err)
	}
	nf := NewNeoForge("test", "test", dir)
	if err := os.WriteFile(filepath.Join(dir, "forge-test-test-installer.jar"), data, 0644); err != nil {
		t.Fatal(err)
	}
	if err := nf.Install(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"run.bat", "run.sh", ".dex/neoforge-install-bootstrapper.jar"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
}
