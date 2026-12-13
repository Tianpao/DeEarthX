package platform

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"dex/backend/utils"

	"resty.dev/v3"
)

func NewFabric(mcv, mlv, path string, options ...bool) XModloader {
	return &Fabric{
		minecraft:     mcv,
		loaderVersion: mlv,
		path:          path,
		bmclapi:       mirrorEnabled(options),
		client: resty.New().
			SetBaseURL("https://bmclapi2.bangbang93.com/").
			SetHeader("User-Agent", "DeEarthX"),
	}
}

type Fabric struct {
	bmclapi bool
	downloadProgress
	minecraft     string
	loaderVersion string
	path          string
	client        *resty.Client
}

type fabricLibrary struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	SHA1 string `json:"sha1"`
	Size int64  `json:"size"`
}

type fabricServerProfile struct {
	MainClass string          `json:"mainClass"`
	Libraries []fabricLibrary `json:"libraries"`
}

func (f *Fabric) Setup() error {
	bmclapi := f.bmclapi == true

	metaBase := "https://meta.fabricmc.net/v2/versions/loader"
	mavenBase := "https://maven.fabricmc.net/"
	if bmclapi {
		metaBase = "https://bmclapi2.bangbang93.com/fabric-meta/v2/versions/loader"
		mavenBase = "https://bmclapi2.bangbang93.com/maven/"
	}

	resp, err := f.client.R().Get(fmt.Sprintf("%s/%s/%s/server/json", metaBase, f.minecraft, f.loaderVersion))
	if err != nil {
		return err
	}

	var profile fabricServerProfile
	if err := parseJSON(resp.Bytes(), &profile); err != nil {
		return err
	}
	if profile.MainClass == "" || len(profile.Libraries) == 0 {
		return fmt.Errorf("no fabric server profile for minecraft %s loader %s", f.minecraft, f.loaderVersion)
	}

	items := make([]utils.DownloadOption, 0, len(profile.Libraries))
	classPath := make([]string, 0, len(profile.Libraries))
	for _, lib := range profile.Libraries {
		name := MTP(lib.Name)
		url := mavenBase + name
		if !bmclapi && lib.URL != "" {
			url = strings.TrimSuffix(lib.URL, "/") + "/" + name
		}
		items = append(items, utils.DownloadOption{
			URL:          url,
			FileSize:     lib.Size,
			FilePath:     filepath.Join(f.path, "libraries", filepath.FromSlash(name)),
			ExpectedHash: lib.SHA1,
		})
		classPath = append(classPath, "libraries/"+name)
	}
	if err := f.downloadFiles(items); err != nil {
		return err
	}

	if err := f.writeLaunchJar(profile.MainClass, classPath); err != nil {
		return err
	}

	return f.wshell()
}

func (f *Fabric) wshell() error {
	javaCmd, err := utils.JavaCommand()
	if err != nil {
		return err
	}
	bat := fmt.Sprintf("@echo off\r\ncd /d \"%%~dp0\"\r\n%s -jar fabric-server-launch.jar nogui\r\npause\r\n", javaCmd)
	sh := fmt.Sprintf("#!/bin/sh\ncd -- \"$(dirname -- \"$0\")\"\nexec %s -jar fabric-server-launch.jar nogui\n", javaCmd)
	if err := os.WriteFile(filepath.Join(f.path, "run.bat"), []byte(bat), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(f.path, "run.sh"), []byte(sh), 0o644)
}

func (f *Fabric) writeLaunchJar(launchMainClass string, classPath []string) error {
	mainClass := "net.fabricmc.loader.impl.launch.server.FabricServerLauncher"
	loaderJar := filepath.Join(f.path, "libraries", filepath.FromSlash(MTP("net.fabricmc:fabric-loader:"+f.loaderVersion)))
	if got := readJarMainClass(loaderJar); got != "" {
		mainClass = got
	}

	var manifest bytes.Buffer
	writeAttr := func(name, value string) {
		line := name + ": " + value
		limit := 72
		for len(line) > limit {
			manifest.WriteString(line[:limit] + "\r\n ")
			line = line[limit:]
			limit = 71
		}
		manifest.WriteString(line + "\r\n")
	}
	writeAttr("Manifest-Version", "1.0")
	writeAttr("Main-Class", mainClass)
	writeAttr("Class-Path", strings.Join(classPath, " "))
	manifest.WriteString("\r\n")

	var jar bytes.Buffer
	zw := zip.NewWriter(&jar)
	w, _ := zw.Create("META-INF/MANIFEST.MF")
	w.Write(manifest.Bytes())
	w, _ = zw.Create("fabric-server-launch.properties")
	w.Write([]byte("launch.mainClass=" + launchMainClass + "\n"))
	zw.Close()

	if err := os.WriteFile(filepath.Join(f.path, "fabric-server-launch.jar"), jar.Bytes(), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(f.path, "fabric-server-launcher.properties"), []byte("serverJar=server.jar\n"), 0o644)
}

func readJarMainClass(jarPath string) string {
	r, err := zip.OpenReader(jarPath)
	if err != nil {
		return ""
	}
	defer r.Close()

	for _, file := range r.File {
		if !strings.EqualFold(file.Name, "META-INF/MANIFEST.MF") {
			continue
		}
		rc, err := file.Open()
		if err != nil {
			return ""
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return ""
		}

		text := strings.ReplaceAll(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n ", "")
		for _, line := range strings.Split(text, "\n") {
			key, value, ok := strings.Cut(line, ":")
			if ok && strings.EqualFold(strings.TrimSpace(key), "Main-Class") {
				return strings.TrimSpace(value)
			}
		}
		return ""
	}

	return ""
}

func (f *Fabric) Installer() error {
	resp, err := f.client.R().Get("fabric-meta/v2/versions/installer")
	if err != nil {
		return err
	}

	var installers []struct {
		URL    string `json:"url"`
		Stable bool   `json:"stable"`
	}
	if err := parseJSON(resp.Bytes(), &installers); err != nil {
		return err
	}

	for _, inst := range installers {
		if inst.Stable {
			return f.download(inst.URL, filepath.Join(f.path, "fabric-installer.jar"))
		}
	}

	return errors.New("no stable fabric installer found")
}

func MTP(coord string) string {
	mjp := strings.Trim(coord, "[]")
	atParts := strings.SplitN(mjp, "@", 2)
	originalName := atParts[0]
	mappingType := "jar"
	if len(atParts) > 1 && atParts[1] != "" {
		mappingType = atParts[1]
	}

	x := strings.Split(originalName, ":")
	group := strings.ReplaceAll(x[0], ".", "/")
	artifact := x[1]
	version := x[2]

	if len(x) > 3 {
		classifier := x[3]
		return fmt.Sprintf("%s/%s/%s/%s-%s-%s.%s", group, artifact, version, artifact, version, classifier, mappingType)
	}
	return fmt.Sprintf("%s/%s/%s/%s-%s.%s", group, artifact, version, artifact, version, mappingType)
}

// FabricVersionEntry represents a single Fabric loader version.
type FabricVersionEntry struct {
	Version string `json:"version"`
	Stable  bool   `json:"stable"`
}

// FetchFabricVersions fetches Fabric loader versions for a given Minecraft version.
func (s *Versions) FetchFabricVersions(mcver string) ([]FabricVersionEntry, error) {
	if mcver == "" {
		return nil, fmt.Errorf("mcver parameter is required")
	}

	cacheKey := "fabric-versions:" + mcver
	if cached, ok := s.cache.Get(cacheKey); ok {
		if result, ok := cached.([]FabricVersionEntry); ok {
			return result, nil
		}
	}

	url := fmt.Sprintf("https://meta.fabricmc.net/v1/versions/loader/%s", mcver)
	resp, err := s.client.R().Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch fabric versions: %w", err)
	}
	if resp.StatusCode() >= 400 {
		return nil, fmt.Errorf("failed to fetch fabric versions: HTTP %d", resp.StatusCode())
	}

	var loaders []struct {
		Loader struct {
			Version string `json:"version"`
			Stable  bool   `json:"stable"`
		} `json:"loader"`
	}

	if err := json.Unmarshal(resp.Bytes(), &loaders); err != nil {
		return nil, fmt.Errorf("failed to parse fabric versions: %w", err)
	}

	result := make([]FabricVersionEntry, len(loaders))
	for i, l := range loaders {
		result[i] = FabricVersionEntry{
			Version: l.Loader.Version,
			Stable:  l.Loader.Stable,
		}
	}

	// Sort stable versions first
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Stable != result[j].Stable {
			return result[i].Stable // stable=true comes first
		}
		return false
	})

	s.cache.Set(cacheKey, result)
	return result, nil
}

func fabricScripts(minecraft, version, java string, standalone bool) []Script {
	command := fmt.Sprintf("%s -jar fabric-installer.jar server -dir . -mcversion %s -loader %s -downloadMinecraft", java, minecraft, version)
	pause := ""
	success := "Install Successfully,Enter Some Key to Exit!"
	if standalone {
		pause = "pause\n"
		success = "Install Successfully, Press any key to exit!"
	}
	run := []Script{
		{Name: "run.bat", Content: fmt.Sprintf("@echo off\n%s -jar fabric-server-launch.jar\n%s", java, pause), Mode: 0644},
		{Name: "run.sh", Content: fmt.Sprintf("#!/bin/bash\n%s -jar fabric-server-launch.jar\n", java), Mode: 0644},
	}
	install := []Script{
		{Name: "install.bat", Content: fmt.Sprintf("@echo off\n%s\necho %s\npause\n", command, success), Mode: 0644},
		{Name: "install.sh", Content: fmt.Sprintf("#!/bin/bash\n%s\n", command), Mode: 0644},
	}
	if standalone {
		return append(install, run...)
	}
	return append(run, install...)
}
