package platform

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"dex/backend/utils"
)

func TestCurseForgeConfiguredAPI(t *testing.T) {
	for _, mode := range []string{"on", "partial", "off"} {

		cf := NewCurseForge(mode)
		if cf.client.BaseURL() != utils.GetMirrorUrls(mode).CurseForgeURL {
			t.Fatalf("mode %s: API does not match config", mode)
		}
		cf.client.Close()
	}
}

func TestCurseForgeMetadataRetries(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method=%s", r.Method)
		}
		if calls.Add(1) == 1 {
			w.WriteHeader(503)
			return
		}
		fmt.Fprint(w, `{"data":[]}`)
	}))
	defer server.Close()
	cf := NewCurseForge()
	defer cf.client.Close()
	cf.client.SetBaseURL(server.URL).SetRetryWaitTime(time.Millisecond).SetRetryMaxWaitTime(2 * time.Millisecond)
	err := cf.DownloadFile(map[string]any{"files": []any{map[string]any{"projectID": 1, "fileID": 2}}}, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatalf("requests=%d, want 2", calls.Load())
	}
}
