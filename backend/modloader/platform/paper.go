package platform

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"strconv"
)

func (s *Versions) paperVersions(endpoint string) ([]string, error) {
	versions := []string{}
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
	return versions, nil
}
func (s *Versions) paperBuilds(endpoint, mcVersion, project string) ([]serverBuild, error) {
	var builds []serverBuild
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
	return builds, nil
}
