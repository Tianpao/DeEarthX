package modloader

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMTP(t *testing.T) {
	cases := map[string]string{
		"net.fabricmc:fabric-loader:0.16.10": "net/fabricmc/fabric-loader/0.16.10/fabric-loader-0.16.10.jar",
		"org.ow2.asm:asm:9.7.1":              "org/ow2/asm/asm/9.7.1/asm-9.7.1.jar",
		"group:artifact:1.0:classifier":      "group/artifact/1.0/artifact-1.0-classifier.jar",
		"[group:artifact:1.0]":               "group/artifact/1.0/artifact-1.0.jar",
		"group:artifact:1.0:mappings@zip":    "group/artifact/1.0/artifact-1.0-mappings.zip",
	}
	for coord, want := range cases {
		if got := MTP(coord); got != want {
			t.Errorf("MTP(%q) = %q, want %q", coord, got, want)
		}
	}
}

func TestWriteLaunchJar(t *testing.T) {
	dir := t.TempDir()
	loaderJar := filepath.Join(dir, "libraries", filepath.FromSlash(MTP("net.fabricmc:fabric-loader:0.16.10")))
	writeTestJar(t, loaderJar, "META-INF/MANIFEST.MF", "Manifest-Version: 1.0\r\nMain-Class: net.fabricmc.loader.impl.launch.server.FabricServerLauncher\r\n\r\n")

	libs := []string{
		"libraries/org/ow2/asm/asm/9.7.1/asm-9.7.1.jar",
		"libraries/org/ow2/asm/asm-analysis/9.7.1/asm-analysis-9.7.1.jar",
		"libraries/org/ow2/asm/asm-commons/9.7.1/asm-commons-9.7.1.jar",
		"libraries/net/fabricmc/intermediary/1.21.1/intermediary-1.21.1.jar",
		"libraries/net/fabricmc/fabric-loader/0.16.10/fabric-loader-0.16.10.jar",
	}
	f := &Fabric{path: dir, loaderVersion: "0.16.10"}
	if err := f.writeLaunchJar("net.fabricmc.loader.impl.launch.knot.KnotServer", libs); err != nil {
		t.Fatal(err)
	}

	launchJar := filepath.Join(dir, "fabric-server-launch.jar")
	manifest := string(readZipEntry(t, launchJar, "META-INF/MANIFEST.MF"))
	for _, line := range strings.Split(manifest, "\r\n") {
		if len(line) > 72 {
			t.Fatalf("manifest line exceeds 72 bytes: %q", line)
		}
	}

	unfolded := strings.ReplaceAll(manifest, "\r\n ", "")
	for _, attribute := range []struct {
		name string
		want string
	}{
		{"Main-Class", "net.fabricmc.loader.impl.launch.server.FabricServerLauncher"},
		{"Class-Path", strings.Join(libs, " ")},
	} {
		prefix := attribute.name + ": "
		found := false
		for _, line := range strings.Split(unfolded, "\r\n") {
			if strings.HasPrefix(line, prefix) {
				if got := strings.TrimPrefix(line, prefix); got != attribute.want {
					t.Fatalf("%s = %q, want %q", attribute.name, got, attribute.want)
				}
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("%s not found in manifest", attribute.name)
		}
	}

	props := string(readZipEntry(t, launchJar, "fabric-server-launch.properties"))
	if want := "launch.mainClass=net.fabricmc.loader.impl.launch.knot.KnotServer\n"; props != want {
		t.Fatalf("properties = %q, want %q", props, want)
	}

	launcherProps, err := os.ReadFile(filepath.Join(dir, "fabric-server-launcher.properties"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "serverJar=server.jar\n"; string(launcherProps) != want {
		t.Fatalf("launcher properties = %q, want %q", launcherProps, want)
	}
}

func TestWriteLaunchJarFallback(t *testing.T) {
	dir := t.TempDir()
	f := &Fabric{path: dir, loaderVersion: "0.16.10"}
	if err := f.writeLaunchJar("net.fabricmc.loader.impl.launch.knot.KnotServer", []string{"libraries/fabric-loader-0.16.10.jar"}); err != nil {
		t.Fatal(err)
	}

	manifest := string(readZipEntry(t, filepath.Join(dir, "fabric-server-launch.jar"), "META-INF/MANIFEST.MF"))
	if !strings.Contains(manifest, "Main-Class: net.fabricmc.loader.impl.launch.server.FabricServerLauncher") {
		t.Fatalf("default Main-Class missing from manifest: %q", manifest)
	}
}

func TestReadJarMainClass(t *testing.T) {
	jarPath := filepath.Join(t.TempDir(), "fabric-loader-0.16.10.jar")
	writeTestJar(t, jarPath, "META-INF/MANIFEST.MF", "Manifest-Version: 1.0\r\nMain-Class: net.fabricmc.loader.impl.launch.\r\n server.FabricServerLauncher\r\n\r\n")

	got := readJarMainClass(jarPath)
	if want := "net.fabricmc.loader.impl.launch.server.FabricServerLauncher"; got != want {
		t.Fatalf("Main-Class = %q, want %q", got, want)
	}
}

func writeTestJar(t *testing.T, path, name, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(file)
	entry, err := zw.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(entry, content); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func readZipEntry(t *testing.T, path, name string) []byte {
	t.Helper()
	r, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	for _, file := range r.File {
		if file.Name != name {
			continue
		}
		rc, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		return data
	}

	t.Fatalf("%s not found in %s", name, path)
	return nil
}
