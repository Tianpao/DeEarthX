package download

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"dex/backend/utils"
)

const serverDownloadUserAgent = "DeEarthX (https://github.com/Tianpao/DeEarthX)"

var (
	serverMinecraftVersion = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)+$`)
	serverBuildNumber      = regexp.MustCompile(`^[0-9]+$`)
)

type ServerBuildEntry struct {
	Version string `json:"version"`
	Latest  bool   `json:"latest"`
	Channel string `json:"channel,omitempty"`
}

type serverBuild struct {
	ServerBuildEntry
	url    string
	sha256 string
}

func serverProjectURL(project string) string {
	switch project {
	case "paper", "folia":
		return "https://fill.papermc.io/v3/projects/" + project
	case "purpur":
		return "https://api.purpurmc.org/v2/purpur"
	default:
		return ""
	}
}

// FetchServerVersions returns the Minecraft releases listed by a server project.
func (s *DownloadService) FetchServerVersions(project string) ([]string, error) {
	endpoint := serverProjectURL(project)
	if endpoint == "" {
		return nil, fmt.Errorf("unsupported server project: %s", project)
	}
	key := "server-versions:" + project
	if cached, ok := s.cache.Get(key); ok {
		return cached.([]string), nil
	}

	versions := []string{}
	if project == "purpur" {
		var response struct{ Versions []string }
		if _, err := s.fetchServerJSON(endpoint, &response, false); err != nil {
			return nil, err
		}
		versions = append(versions, response.Versions...)
	} else {
		var response struct{ Versions map[string][]string }
		if _, err := s.fetchServerJSON(endpoint, &response, false); err != nil {
			return nil, err
		}
		for _, group := range response.Versions {
			for _, version := range group {
				if serverMinecraftVersion.MatchString(version) {
					versions = append(versions, version)
				}
			}
		}
	}
	s.cache.Set(key, versions)
	return versions, nil
}

func (s *DownloadService) FetchServerBuilds(project, mcVersion string) ([]ServerBuildEntry, error) {
	builds, err := s.serverBuilds(project, mcVersion)
	if err != nil {
		return nil, err
	}
	entries := make([]ServerBuildEntry, 0, len(builds))
	for _, build := range builds {
		entries = append(entries, build.ServerBuildEntry)
	}
	return entries, nil
}

func (s *DownloadService) serverBuilds(project, mcVersion string) ([]serverBuild, error) {
	endpoint := serverProjectURL(project)
	if endpoint == "" || !serverMinecraftVersion.MatchString(mcVersion) {
		return nil, fmt.Errorf("invalid server project or Minecraft version")
	}
	key := "server-builds:" + project + ":" + mcVersion
	if cached, ok := s.cache.Get(key); ok {
		return cached.([]serverBuild), nil
	}

	var builds []serverBuild
	if project == "purpur" {
		versionURL := endpoint + "/" + mcVersion
		var response struct {
			Builds struct {
				Latest string
				All    []string
			}
		}
		found, err := s.fetchServerJSON(versionURL, &response, true)
		if err != nil {
			return nil, err
		}
		if found {
			for _, version := range response.Builds.All {
				if serverBuildNumber.MatchString(version) {
					builds = append(builds, serverBuild{
						ServerBuildEntry: ServerBuildEntry{Version: version, Latest: version == response.Builds.Latest},
						url:              versionURL + "/" + version + "/download",
					})
				}
			}
		}
	} else {
		var response []struct {
			ID        int
			Channel   string
			Downloads map[string]struct {
				URL       string
				Checksums struct{ SHA256 string }
			}
		}
		if _, err := s.fetchServerJSON(endpoint+"/versions/"+mcVersion+"/builds", &response, true); err != nil {
			return nil, err
		}
		for _, build := range response {
			artifact, ok := build.Downloads["server:default"]
			if !ok {
				continue
			}
			artifactURL, err := url.Parse(artifact.URL)
			if err != nil || artifactURL.Scheme != "https" || artifactURL.Hostname() != "fill-data.papermc.io" {
				return nil, fmt.Errorf("invalid %s download URL for build %d", project, build.ID)
			}
			digest, err := hex.DecodeString(artifact.Checksums.SHA256)
			if err != nil || len(digest) != sha256.Size {
				return nil, fmt.Errorf("invalid %s SHA-256 for build %d", project, build.ID)
			}
			builds = append(builds, serverBuild{
				ServerBuildEntry: ServerBuildEntry{Version: strconv.Itoa(build.ID), Channel: build.Channel},
				url:              artifact.URL,
				sha256:           artifact.Checksums.SHA256,
			})
		}
	}
	sort.SliceStable(builds, func(i, j int) bool {
		a, b := builds[i].Version, builds[j].Version
		if len(a) != len(b) {
			return len(a) > len(b)
		}
		return a > b
	})
	if project != "purpur" && len(builds) > 0 {
		builds[0].Latest = true
	}
	s.cache.Set(key, builds)
	return builds, nil
}

func (s *DownloadService) fetchServerJSON(endpoint string, result any, allowNotFound bool) (bool, error) {
	response, err := s.client.R().SetHeader("User-Agent", serverDownloadUserAgent).Get(endpoint)
	if err != nil {
		return false, fmt.Errorf("fetch %s: %w", endpoint, err)
	}
	if allowNotFound && response.StatusCode() == http.StatusNotFound {
		return false, nil
	}
	if response.StatusCode() != http.StatusOK {
		return false, fmt.Errorf("fetch %s: HTTP %d", endpoint, response.StatusCode())
	}
	if err := json.Unmarshal(response.Bytes(), result); err != nil {
		return false, fmt.Errorf("decode %s: %w", endpoint, err)
	}
	return true, nil
}

func (s *DownloadService) downloadServerJar(project, mcVersion, buildVersion, dir string, progress func(int, int, string)) error {
	builds, err := s.serverBuilds(project, mcVersion)
	if err != nil {
		return err
	}
	for _, build := range builds {
		if build.Version != buildVersion {
			continue
		}
		name := strings.Join([]string{project, mcVersion, buildVersion}, "-") + ".jar"
		path := filepath.Join(dir, name)
		client := utils.NewDownloadClient()
		progress(1, 0, name)
		if err := client.DownloadSHA256(build.url, path, build.sha256, serverDownloadUserAgent); err != nil {
			return err
		}
		progress(1, 1, name)
		return nil
	}
	return fmt.Errorf("%s build %s for Minecraft %s is unavailable", project, buildVersion, mcVersion)
}
