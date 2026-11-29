package modloader

import (
	"dex/backend/utils"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestDownloadProgress(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte("test"))
	}))
	defer server.Close()

	for _, tc := range []struct {
		name  string
		batch bool
		fail  bool
	}{
		{name: "single"},
		{name: "batch", batch: true},
		{name: "failure", fail: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var counts []int
			p := downloadProgress{}
			p.SetProgress(func(total, completed int, name string) {
				if total != 1 {
					t.Errorf("total = %d, want 1", total)
				}
				counts = append(counts, completed)
			})
			url := server.URL
			if tc.fail {
				url += "/missing"
			}
			path := filepath.Join(t.TempDir(), "file.jar")
			var err error
			if tc.batch {
				err = p.downloadFiles([]utils.DownloadOption{{URL: url, FilePath: path}})
			} else {
				err = p.download(url, path)
			}
			if (err != nil) != tc.fail {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(counts) == 0 || counts[0] != 0 {
				t.Fatalf("missing start progress: %v", counts)
			}
			if tc.fail {
				if len(counts) != 1 {
					t.Fatalf("failed download reported success: %v", counts)
				}
			} else if len(counts) != 2 || counts[1] != 1 {
				t.Fatalf("missing completion progress: %v", counts)
			}
		})
	}
}

func TestEmptyDownloadProgress(t *testing.T) {
	calls := 0
	p := downloadProgress{}
	p.SetProgress(func(total, completed int, name string) {
		calls++
		if total != 0 || completed != 0 {
			t.Errorf("unexpected empty progress: %d/%d", completed, total)
		}
	})
	if err := p.downloadFiles(nil); err != nil || calls != 1 {
		t.Fatalf("empty download: calls=%d error=%v", calls, err)
	}
}
