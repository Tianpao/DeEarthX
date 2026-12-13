package platform

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"dex/backend/utils"

	"resty.dev/v3"
)

//go:embed assets/neoforge/neoforge-install-bootstrapper.jar
var neoForgeBootstrapper []byte

const neoForgeBootstrapperPath = ".dex/neoforge-install-bootstrapper.jar"

func NewNeoForge(mcv, mlv, path string, options ...bool) *NeoForge {
	nf := &NeoForge{
		Forge: NewForge(mcv, mlv, path, options...),
	}

	// Override the client with NeoForge-specific base URL
	bmclapi := nf.bmclapi
	baseURL := "https://maven.neoforged.net/releases/"
	if bmclapi == true {
		baseURL = "https://bmclapi2.bangbang93.com/"
	}

	nf.client = resty.New().
		SetBaseURL(baseURL).
		SetHeader("User-Agent", "DeEarthX")

	return nf
}

type NeoForge struct {
	*Forge
}

func (nf *NeoForge) Setup() error {
	if _, err := utils.JavaCommand(); err != nil {
		return err
	}
	// Step 1: Download installer
	if err := nf.Installer(); err != nil {
		return fmt.Errorf("neoforge installer download failed: %w", err)
	}

	// The bootstrapper rewrites the installer's actual dependency URLs, preserving
	// checksums and processors. No separate, duplicate library prefetch is needed.
	if err := nf.Install(); err != nil {
		return fmt.Errorf("neoforge install failed: %w", err)
	}

	// Note: NeoForge does NOT call wshell() - no separate wrapper jar needed
	return nil
}

func (nf *NeoForge) writeBootstrapper() error {
	file := filepath.Join(nf.path, filepath.FromSlash(neoForgeBootstrapperPath))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, neoForgeBootstrapper, 0o644)
}

func neoForgeMirrorCommand(java, installer string, windows bool) string {
	separator := ":"
	if windows {
		separator = ";"
	}
	return fmt.Sprintf(`%s -cp "%s%s%s" com.bangbang93.NeoForgeInstaller --installServer`, java, neoForgeBootstrapperPath, separator, installer)
}

// Install overrides Forge.Install: NeoForge's --mirror alone does not rewrite
// artifact URLs in modern installers.
func (nf *NeoForge) Install() error {
	java, err := utils.JavaCommand()
	if err != nil {
		return err
	}
	installer := fmt.Sprintf("forge-%s-%s-installer.jar", nf.minecraft, nf.loaderVersion)
	command := fmt.Sprintf(`%s -jar "%s" --installServer`, java, installer)
	if nf.bmclapi == true {
		if err := nf.writeBootstrapper(); err != nil {
			return err
		}
		command = neoForgeMirrorCommand(java, installer, runtime.GOOS == "windows")
	}
	return utils.ExecPromise(command, nf.path)
}

// WriteChinaScripts emits portable scripts: Java is resolved on the target
// machine, not the machine that exported the pack.
func (nf *NeoForge) WriteChinaScripts() error {
	if err := nf.writeBootstrapper(); err != nil {
		return err
	}
	installer := fmt.Sprintf("forge-%s-%s-installer.jar", nf.minecraft, nf.loaderVersion)
	bat := "@echo off\r\ncd /d \"%~dp0\"\r\n" + neoForgeMirrorCommand("java", installer, true) + "\r\nif errorlevel 1 exit /b 1\r\npause\r\n"
	sh := "#!/bin/sh\nset -eu\ncd -- \"$(dirname -- \"$0\")\"\n" + neoForgeMirrorCommand("java", installer, false) + "\n"
	if err := os.WriteFile(filepath.Join(nf.path, "install_china.bat"), []byte(bat), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(nf.path, "install_china.sh"), []byte(sh), 0o755)
}

func (nf *NeoForge) Installer() error {
	bmclapi := nf.bmclapi

	var fullURL string
	if bmclapi == true {
		fullURL = "https://bmclapi2.bangbang93.com/neoforge/version/" + nf.loaderVersion + "/download/installer.jar"
	} else {
		fullURL = "https://maven.neoforged.net/releases/net/neoforged/neoforge/" + nf.loaderVersion + "/neoforge-" + nf.loaderVersion + "-installer.jar"
	}

	filePath := filepath.Join(nf.path, fmt.Sprintf("forge-%s-%s-installer.jar", nf.minecraft, nf.loaderVersion))

	// Use chunked download for large installer jars
	return nf.download(fullURL, filePath)
}

// NeoForgeVersionEntry represents a single NeoForge build version.
type NeoForgeVersionEntry struct {
	Version       string `json:"version"`
	Mcversion     string `json:"mcversion"`
	InstallerPath string `json:"installerPath"`
	Latest        bool   `json:"latest"`
}

// FetchNeoForgeVersions fetches NeoForge build versions for a given Minecraft version.
func (s *Versions) FetchNeoForgeVersions(mcver string) ([]NeoForgeVersionEntry, error) {
	if mcver == "" {
		return nil, fmt.Errorf("mcver parameter is required")
	}

	cacheKey := "neoforge-versions:" + mcver
	if cached, ok := s.cache.Get(cacheKey); ok {
		if result, ok := cached.([]NeoForgeVersionEntry); ok {
			return result, nil
		}
	}

	url := fmt.Sprintf("https://bmclapi2.bangbang93.com/neoforge/list/%s", mcver)
	resp, err := s.client.R().Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch neoforge versions: %w", err)
	}
	if resp.StatusCode() >= 400 {
		return nil, fmt.Errorf("failed to fetch neoforge versions: HTTP %d", resp.StatusCode())
	}

	var builds []struct {
		Version       string `json:"version"`
		Mcversion     string `json:"mcversion"`
		InstallerPath string `json:"installerPath"`
	}

	if err := json.Unmarshal(resp.Bytes(), &builds); err != nil {
		return nil, fmt.Errorf("failed to parse neoforge versions: %w", err)
	}

	result := make([]NeoForgeVersionEntry, len(builds))
	for i, build := range builds {
		result[i] = NeoForgeVersionEntry{
			Version:       build.Version,
			Mcversion:     build.Mcversion,
			InstallerPath: build.InstallerPath,
			Latest:        i == len(builds)-1, // last one is latest
		}
	}

	s.cache.Set(cacheKey, result)
	return result, nil
}
