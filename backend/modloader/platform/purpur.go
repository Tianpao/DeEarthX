package platform

func (s *Versions) purpurVersions(endpoint string) ([]string, error) {
	versions := []string{}
	var response struct{ Versions []string }
	if _, err := s.fetchServerJSON(endpoint, &response, false); err != nil {
		return nil, err
	}
	versions = append(versions, response.Versions...)
	return versions, nil
}
func (s *Versions) purpurBuilds(endpoint, mcVersion string) ([]serverBuild, error) {
	var builds []serverBuild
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
	return builds, nil
}
