package platform

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"dex/backend/utils"

	"resty.dev/v3"
)

// Download progress is scoped to the current file or library batch, not Java's installer.
type downloadProgress struct {
	progress func(total, completed int, name string)
}

func (p *downloadProgress) SetProgress(fn func(total, completed int, name string)) {
	p.progress = fn
}

func (p *downloadProgress) download(url, path string, hash ...string) error {
	if p.progress != nil {
		p.progress(1, 0, path)
	}
	err := utils.NewDownloadClient().Download(url, path, hash...)
	if err == nil && p.progress != nil {
		p.progress(1, 1, path)
	}
	return err
}

func (p *downloadProgress) downloadFiles(items []utils.DownloadOption) error {
	return utils.WFastDownload(items, p.progress)
}

type XModloader interface {
	Setup() error
	Installer() error
	SetProgress(func(total, completed int, name string))
}

// parseJSON is a helper to parse JSON bytes into a target struct.
func parseJSON(data []byte, v any) error {
	return json.Unmarshal(data, v)
}

func mirrorEnabled(options []bool) bool { return len(options) > 0 && options[0] }

func ValidServerVersion(minecraft, build string) bool {
	return serverMinecraftVersion.MatchString(minecraft) && serverBuildNumber.MatchString(build)
}

type Script struct {
	Name    string
	Content string
	Mode    os.FileMode
}

func InstallScripts(loader, minecraft, version, java string, standalone bool) []Script {
	switch loader {
	case "forge", "neoforge":
		return forgeScripts(loader, minecraft, version, java, standalone)
	case "fabric", "fabric-loader":
		return fabricScripts(minecraft, version, java, standalone)
	default:
		return nil
	}
}

type Versions struct {
	client  *resty.Client
	cache   *utils.Cache
	bmclapi atomic.Bool
}

func NewVersions(bmclapi bool) *Versions {
	s := &Versions{client: resty.New().SetHeader("User-Agent", "DeEarthX").SetTimeout(30 * time.Second).SetRetryCount(2), cache: utils.NewCache(5 * time.Minute)}
	s.SetMirror(bmclapi)
	return s
}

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

func ServerProjectURL(project string) string {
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
func (s *Versions) FetchServerVersions(project string) ([]string, error) {
	endpoint := ServerProjectURL(project)
	if endpoint == "" {
		return nil, fmt.Errorf("unsupported server project: %s", project)
	}
	key := "server-versions:" + project
	if cached, ok := s.cache.Get(key); ok {
		return cached.([]string), nil
	}

	versions := []string{}
	var err error
	if project == "purpur" {
		versions, err = s.purpurVersions(endpoint)
	} else {
		versions, err = s.paperVersions(endpoint)
	}
	if err != nil {
		return nil, err
	}
	s.cache.Set(key, versions)
	return versions, nil
}

func (s *Versions) FetchServerBuilds(project, mcVersion string) ([]ServerBuildEntry, error) {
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

func (s *Versions) serverBuilds(project, mcVersion string) ([]serverBuild, error) {
	endpoint := ServerProjectURL(project)
	if endpoint == "" || !serverMinecraftVersion.MatchString(mcVersion) {
		return nil, fmt.Errorf("invalid server project or Minecraft version")
	}
	key := "server-builds:" + project + ":" + mcVersion
	if cached, ok := s.cache.Get(key); ok {
		return cached.([]serverBuild), nil
	}

	var builds []serverBuild
	var err error
	if project == "purpur" {
		builds, err = s.purpurBuilds(endpoint, mcVersion)
	} else {
		builds, err = s.paperBuilds(endpoint, mcVersion, project)
	}
	if err != nil {
		return nil, err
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

func (s *Versions) fetchServerJSON(endpoint string, result any, allowNotFound bool) (bool, error) {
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

func (s *Versions) DownloadServerJar(project, mcVersion, buildVersion, dir string, progress func(int, int, string)) error {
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

func (s *Versions) SetMirror(enabled bool) { s.bmclapi.Store(enabled) }
