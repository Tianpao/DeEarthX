package platform

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"dex/backend/utils"

	"resty.dev/v3"
)

func NewForge(mcv, mlv, path string, options ...bool) *Forge {
	f := &Forge{
		minecraft:     mcv,
		loaderVersion: mlv,
		path:          path,
		bmclapi:       mirrorEnabled(options),
	}

	bmclapi := f.bmclapi
	baseURL := "http://maven.minecraftforge.net/"
	if bmclapi == true {
		baseURL = "https://bmclapi2.bangbang93.com/"
	}

	f.client = resty.New().
		SetBaseURL(baseURL).
		SetHeader("User-Agent", "DeEarthX")

	return f
}

type Forge struct {
	bmclapi bool
	downloadProgress
	minecraft     string
	loaderVersion string
	path          string
	client        *resty.Client
}

func (f *Forge) Setup() error {
	if _, err := utils.JavaCommand(); err != nil {
		return err
	}
	// Step 1: Download installer
	if err := f.Installer(); err != nil {
		return fmt.Errorf("forge installer download failed: %w", err)
	}

	// Step 2: Download libraries (if BMCLAPI mirror enabled and MC > 1.10)
	bmclapi := f.bmclapi
	if bmclapi == true && utils.VersionCompare(f.minecraft, "1.10") == 1 {
		if err := f.Library(); err != nil {
			return fmt.Errorf("forge library download failed: %w", err)
		}
	}

	// Step 3: Run installer
	if err := f.Install(); err != nil {
		return fmt.Errorf("forge install failed: %w", err)
	}

	// Step 4: Write shell scripts for MC < 1.18
	if utils.VersionCompare(f.minecraft, "1.18.0") == -1 {
		if err := f.wshell(); err != nil {
			return fmt.Errorf("forge shell script generation failed: %w", err)
		}
	}

	return nil
}

func (f *Forge) Installer() error {
	bmclapi := f.bmclapi

	relURL := fmt.Sprintf("forge/download?mcversion=%s&version=%s&category=installer&format=jar", f.minecraft, f.loaderVersion)
	if utils.VersionCompare(f.minecraft, "1.10") != 1 {
		relURL += "&branch=" + f.minecraft
	}

	var expectedHash string

	if bmclapi == true {
		// Try to get hash from BMCLAPI forge info
		forgeInfoURL := fmt.Sprintf("forge/minecraft/%s", f.minecraft)
		resp, err := f.client.R().Get(forgeInfoURL)
		if err == nil && resp.StatusCode() < 400 {
			var forgeBuilds []ForgeBuild
			if err := parseJSON(resp.Bytes(), &forgeBuilds); err == nil {
				for _, build := range forgeBuilds {
					if build.Version == f.loaderVersion {
						for _, file := range build.Files {
							if file.Category == "installer" && file.Format == "jar" {
								expectedHash = file.Hash
								break
							}
						}
					}
				}
			}
		}
	} else {
		// Official Maven URL
		relURL = fmt.Sprintf("net/minecraftforge/forge/%s-%s/forge-%s-%s-installer.jar",
			f.minecraft, f.loaderVersion, f.minecraft, f.loaderVersion)
	}

	// Build full URL for chunked download
	// Note: resty's SetBaseURL trims the trailing slash, so join with an explicit "/"
	baseURL := strings.TrimSuffix(f.client.BaseURL(), "/")
	fullURL := baseURL + "/" + relURL

	filePath := filepath.Join(f.path, fmt.Sprintf("forge-%s-%s-installer.jar", f.minecraft, f.loaderVersion))
	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		return err
	}

	// Use chunked download for the installer jar
	if expectedHash != "" {
		if err := f.download(fullURL, filePath, expectedHash); err != nil {
			// Hash verification failed, retry once
			slog.Warn("Forge installer hash verification failed, deleting and retrying")
			os.Remove(filePath)

			if err := f.download(fullURL, filePath, expectedHash); err != nil {
				return fmt.Errorf("forge installer hash verification failed after retry: %w", err)
			}
		}
	} else {
		if err := f.download(fullURL, filePath); err != nil {
			return fmt.Errorf("failed to download forge installer: %w", err)
		}
	}

	return nil
}

func (f *Forge) Library() error {
	var downloadItems []utils.DownloadOption

	installerPath := filepath.Join(f.path, fmt.Sprintf("forge-%s-%s-installer.jar", f.minecraft, f.loaderVersion))
	r, err := zip.OpenReader(installerPath)
	if err != nil {
		return fmt.Errorf("failed to open forge installer jar: %w", err)
	}
	defer r.Close()

	for _, file := range r.File {
		if file.Name == "version.json" || file.Name == "install_profile.json" {
			data, err := readZipFile(file)
			if err != nil {
				continue
			}

			var profile struct {
				Libraries []struct {
					Downloads struct {
						Artifact struct {
							Path string `json:"path"`
						} `json:"artifact"`
					} `json:"downloads"`
				} `json:"libraries"`
				Data struct {
					MOJMAPS struct {
						Server string `json:"server"`
					} `json:"MOJMAPS"`
					MAPPINGS struct {
						Server string `json:"server"`
					} `json:"MAPPINGS"`
				} `json:"data"`
			}

			if err := parseJSON(data, &profile); err != nil {
				continue
			}

			// Add library downloads
			for _, lib := range profile.Libraries {
				if lib.Downloads.Artifact.Path != "" {
					libPath := lib.Downloads.Artifact.Path
					downloadItems = append(downloadItems, utils.DownloadOption{
						URL:        "https://bmclapi2.bangbang93.com/maven/" + libPath,
						FilePath:   filepath.Join(f.path, "libraries", libPath),
						UseChunked: false,
					})
				}
			}

			// Handle install_profile.json specific logic
			if file.Name == "install_profile.json" {
				// NeoForge 26.x+ doesn't need mappings
				if utils.VersionCompare(f.loaderVersion, "26") >= 0 {
					continue
				}

				// MC >= 1.18: download MOJMAPS
				if utils.VersionCompare(f.minecraft, "1.18") >= 0 && profile.Data.MOJMAPS.Server != "" {
					mojPath := MTP(profile.Data.MOJMAPS.Server)

					// Fetch version JSON to get server_mappings URL
					resp, err := f.client.R().Get("version/" + f.minecraft + "/json")
					if err == nil && resp.StatusCode() < 400 {
						var versionJSON struct {
							Downloads struct {
								ServerMappings struct {
									URL string `json:"url"`
								} `json:"server_mappings"`
							} `json:"downloads"`
						}
						if err := parseJSON(resp.Bytes(), &versionJSON); err == nil {
							parsedURL, _ := url.Parse(versionJSON.Downloads.ServerMappings.URL)
							if parsedURL != nil {
								downloadItems = append(downloadItems, utils.DownloadOption{
									URL:        "https://bmclapi2.bangbang93.com/" + strings.TrimPrefix(parsedURL.Path, "/"),
									FilePath:   filepath.Join(f.path, "libraries", mojPath),
									UseChunked: false,
								})
							}
						}
					}
				}

				// MC > 1.12.2: download MCP Mappings
				if utils.VersionCompare(f.minecraft, "1.12.2") == 1 && profile.Data.MAPPINGS.Server != "" {
					mappingPath := MTP(strings.Replace(profile.Data.MAPPINGS.Server, ":mappings@txt", "@zip", 1))
					downloadItems = append(downloadItems, utils.DownloadOption{
						URL:        "https://bmclapi2.bangbang93.com/maven/" + mappingPath,
						FilePath:   filepath.Join(f.path, "libraries", mappingPath),
						UseChunked: false,
					})
				}
			}
		}
	}

	// Deduplicate download items
	downloadItems = dedupDownloadItems(downloadItems)

	return f.downloadFiles(downloadItems)
}

func (f *Forge) Install() error {
	javaCmd, err := utils.JavaCommand()
	if err != nil {
		return err
	}
	cmd := fmt.Sprintf("%s -jar forge-%s-%s-installer.jar --installServer", javaCmd, f.minecraft, f.loaderVersion)

	bmclapi := f.bmclapi
	if bmclapi == true && utils.VersionCompare(f.minecraft, "1.10") == 1 {
		cmd += " --mirror https://bmclapi2.bangbang93.com/maven/"
	}

	if err := utils.ExecPromise(cmd, f.path); err != nil {
		return fmt.Errorf("forge install failed: %w", err)
	}

	return nil
}

func (f *Forge) wshell() error {
	javaCmd, err := utils.JavaCommand()
	if err != nil {
		return err
	}
	cmd := fmt.Sprintf("%s -jar forge-%s-%s.jar", javaCmd, f.minecraft, f.loaderVersion)
	if utils.VersionCompare(f.minecraft, "1.10.0") == -1 {
		cmd = fmt.Sprintf("%s -jar forge-%s-%s-%s-universal.jar", javaCmd, f.minecraft, f.loaderVersion, f.minecraft)
	}

	batContent := fmt.Sprintf("@echo off\n%s", cmd)
	shContent := fmt.Sprintf("#!/bin/bash\n%s", cmd)

	if err := os.WriteFile(filepath.Join(f.path, "run.bat"), []byte(batContent), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(f.path, "run.sh"), []byte(shContent), 0o644)
}

// ForgeBuild represents a Forge build from BMCLAPI.
type ForgeBuild struct {
	Version string      `json:"version"`
	Files   []ForgeFile `json:"files"`
}

// ForgeFile represents a file within a Forge build.
type ForgeFile struct {
	Format   string `json:"format"`
	Category string `json:"category"`
	Hash     string `json:"hash"`
}

// dedupDownloadItems removes duplicate download items by URL.
func dedupDownloadItems(items []utils.DownloadOption) []utils.DownloadOption {
	seen := make(map[string]bool)
	var result []utils.DownloadOption
	for _, item := range items {
		if !seen[item.URL] {
			seen[item.URL] = true
			result = append(result, item)
		}
	}
	return result
}

// ForgePromoEntry holds latest/recommended version info for a MC version.
type ForgePromoEntry struct {
	Latest      string `json:"latest,omitempty"`
	Recommended string `json:"recommended,omitempty"`
}

// ForgeVersionEntry represents a single Forge build version.
type ForgeVersionEntry struct {
	Version   string `json:"version"`
	Mcversion string `json:"mcversion"`
	Hash      string `json:"hash,omitempty"`
}

// FetchForgePromos fetches Forge latest/recommended promo badges from BMCLAPI.
func (s *Versions) FetchForgePromos() (map[string]ForgePromoEntry, error) {
	// Check cache
	if cached, ok := s.cache.Get("forge-promos"); ok {
		if result, ok := cached.(map[string]ForgePromoEntry); ok {
			return result, nil
		}
	}

	resp, err := s.client.R().Get("https://bmclapi2.bangbang93.com/forge/promos")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch forge promos: %w", err)
	}
	if resp.StatusCode() >= 400 {
		return nil, fmt.Errorf("failed to fetch forge promos: HTTP %d", resp.StatusCode())
	}

	var promos []struct {
		Name  string `json:"name"`
		Build struct {
			Mcversion string `json:"mcversion"`
			Version   string `json:"version"`
		} `json:"build"`
	}

	if err := json.Unmarshal(resp.Bytes(), &promos); err != nil {
		return nil, fmt.Errorf("failed to parse forge promos: %w", err)
	}

	result := make(map[string]ForgePromoEntry)
	for _, entry := range promos {
		if entry.Build.Mcversion == "" {
			continue
		}
		promo := result[entry.Build.Mcversion]
		if strings.HasSuffix(entry.Name, "-latest") {
			promo.Latest = entry.Build.Version
		} else if strings.HasSuffix(entry.Name, "-recommended") {
			promo.Recommended = entry.Build.Version
		}
		result[entry.Build.Mcversion] = promo
	}

	s.cache.Set("forge-promos", result)
	return result, nil
}

// FetchForgeVersions fetches Forge build versions for a given Minecraft version.
func (s *Versions) FetchForgeVersions(mcver string) ([]ForgeVersionEntry, error) {
	if mcver == "" {
		return nil, fmt.Errorf("mcver parameter is required")
	}

	cacheKey := "forge-versions:" + mcver
	if cached, ok := s.cache.Get(cacheKey); ok {
		if result, ok := cached.([]ForgeVersionEntry); ok {
			return result, nil
		}
	}

	url := fmt.Sprintf("https://bmclapi2.bangbang93.com/forge/minecraft/%s", mcver)
	resp, err := s.client.R().Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch forge versions: %w", err)
	}
	if resp.StatusCode() >= 400 {
		return nil, fmt.Errorf("failed to fetch forge versions: HTTP %d", resp.StatusCode())
	}

	var builds []struct {
		Version   string `json:"version"`
		Mcversion string `json:"mcversion"`
		Files     []struct {
			Format   string `json:"format"`
			Category string `json:"category"`
			Hash     string `json:"hash"`
		} `json:"files"`
	}

	if err := json.Unmarshal(resp.Bytes(), &builds); err != nil {
		return nil, fmt.Errorf("failed to parse forge versions: %w", err)
	}

	result := make([]ForgeVersionEntry, len(builds))
	for i, build := range builds {
		entry := ForgeVersionEntry{
			Version:   build.Version,
			Mcversion: build.Mcversion,
		}
		for _, file := range build.Files {
			if file.Category == "installer" && file.Format == "jar" {
				entry.Hash = file.Hash
				break
			}
		}
		result[i] = entry
	}

	s.cache.Set(cacheKey, result)
	return result, nil
}

func forgeScripts(loader, minecraft, version, java string, standalone bool) []Script {
	command := fmt.Sprintf("%s -jar forge-%s-%s-installer.jar --installServer", java, minecraft, version)
	scripts := []Script{}
	add := func(name, content string) {
		scripts = append(scripts, Script{Name: name, Content: content, Mode: 0644})
	}
	if !standalone {
		add("install.bat", fmt.Sprintf("@echo off\n%s\necho Install Successfully,Enter Some Key to Exit!\npause\n", command))
		add("install.sh", fmt.Sprintf("#!/bin/bash\n%s\n", command))
		return scripts
	}
	add("install_forge.bat", fmt.Sprintf("@echo off\n%s\necho Install Successfully, Press any key to exit!\npause\n", command))
	add("install_forge.sh", fmt.Sprintf("#!/bin/bash\n%s\n", command))
	if loader != "neoforge" {
		china := command + " --mirror https://bmclapi2.bangbang93.com/maven/"
		add("install_china.bat", fmt.Sprintf("@echo off\n%s\necho Install Successfully, Press any key to exit!\npause\n", china))
		add("install_china.sh", fmt.Sprintf("#!/bin/bash\n%s\n", china))
	}
	if utils.VersionCompare(minecraft, "1.16.5") < 0 {
		add("run.sh", fmt.Sprintf("#!/bin/bash\n%s -jar forge-%s-%s.jar\n", java, minecraft, version))
	}
	return scripts
}
