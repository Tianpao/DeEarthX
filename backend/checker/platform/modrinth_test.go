package platform

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	checkerutils "dex/backend/checker/utils"
)

func TestModrinthSharedQueryPreservesDistinctPolicies(t *testing.T) {
	for _, policy := range []struct {
		client, server string
		hash, project  checkerutils.SideVerdict
	}{
		{"required", "unsupported", checkerutils.VerdictClient, checkerutils.VerdictClient},
		{"required", "required", checkerutils.VerdictServer, checkerutils.VerdictClient},
		{"optional", "unsupported", checkerutils.VerdictServer, checkerutils.VerdictClient},
		{"optional", "required", checkerutils.VerdictServer, checkerutils.VerdictServer},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/v2/version_files" {
				fmt.Fprint(w, `{"hash":{"project_id":"project"}}`)
				return
			}
			fmt.Fprintf(w, `[{"id":"project","client_side":%q,"server_side":%q}]`, policy.client, policy.server)
		}))
		hash := NewHashFilter()
		hash.urls.ModrinthURL = server.URL
		project := NewModrinthFilter()
		project.urls.ModrinthURL = server.URL
		files := []checkerutils.FileInfo{{Filename: "test.jar", Hash: "hash", Infos: []checkerutils.InfoFile{{Name: "modrinth.json", Data: `{"project_id":"project"}`}}}}
		if got := hash.Verdicts(files)["test.jar"]; got != policy.hash {
			t.Errorf("hash %s/%s: %v", policy.client, policy.server, got)
		}
		if got := project.Verdicts(files)["test.jar"]; got != policy.project {
			t.Errorf("project %s/%s: %v", policy.client, policy.server, got)
		}
		hash.client.Close()
		project.client.Close()
		server.Close()
	}
}
