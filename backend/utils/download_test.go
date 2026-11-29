package utils

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestDownloadBodyTimeoutDiagnostics(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/mirror" {
			http.Redirect(w, r, "/cdn", http.StatusFound)
			return
		}
		w.Header().Set("Content-Length", "100")
		fmt.Fprint(w, "short")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer server.Close()
	client := NewDownloadClient()
	defer client.client.Close()
	client.client.SetTimeout(200 * time.Millisecond)
	path := filepath.Join(t.TempDir(), "mod.jar")
	err := client.downloadOnce(server.URL+"/mirror", path)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected body timeout, got %v", err)
	}
	for _, detail := range []string{"download transfer failed", "final=" + server.URL + "/cdn", "received=5", "expected=100", "elapsed="} {
		if !strings.Contains(err.Error(), detail) {
			t.Errorf("missing %q in %v", detail, err)
		}
	}
	for _, name := range []string{path, path + ".downloading"} {
		if _, statErr := os.Stat(name); !os.IsNotExist(statErr) {
			t.Errorf("partial download left behind: %s", name)
		}
	}
}

func TestDownloadRetries(t *testing.T) {
	for _, failure := range []string{"503", "429", "truncated", "hash"} {
		t.Run(failure, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if calls.Add(1) == 1 {
					switch failure {
					case "503":
						w.WriteHeader(503)
					case "429":
						w.WriteHeader(429)
					case "truncated":
						w.Header().Set("Content-Length", "100")
						fmt.Fprint(w, "short")
					case "hash":
						fmt.Fprint(w, "bad")
					}
					return
				}
				fmt.Fprint(w, "hello")
			}))
			defer server.Close()
			client := NewDownloadClient()
			defer client.client.Close()
			path := filepath.Join(t.TempDir(), "mod.jar")
			if err := client.Download(server.URL, path, "aaf4c61ddcc5e8a2dabede0f3b482cd9aea9434d"); err != nil {
				t.Fatal(err)
			}
			if calls.Load() != 2 {
				t.Fatalf("requests = %d, want 2", calls.Load())
			}
			data, err := os.ReadFile(path)
			if err != nil || string(data) != "hello" {
				t.Fatalf("file = %q, error = %v", data, err)
			}
		})
	}
}

func TestSmallFileSingleGET(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != http.MethodGet {
			t.Errorf("unexpected %s", r.Method)
		}
		fmt.Fprint(w, "hello")
	}))
	defer server.Close()
	var completed int
	err := WFastDownload([]DownloadOption{{URL: server.URL, FilePath: filepath.Join(t.TempDir(), "mod.jar"), FileSize: 5, UseChunked: true}}, func(total, done int, _ string) { completed = done })
	if err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 1 || completed != 1 {
		t.Fatalf("requests=%d completed=%d", calls.Load(), completed)
	}
}

func TestDownloadPermanentFailure(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(404)
	}))
	defer server.Close()
	err := WFastDownload([]DownloadOption{{URL: server.URL, FilePath: filepath.Join(t.TempDir(), "missing.jar"), FileSize: 5, UseChunked: true}}, nil)
	if err == nil {
		t.Fatal("expected failure")
	}
	if calls.Load() != 1 {
		t.Fatalf("requests=%d, want 1 for permanent 404", calls.Load())
	}
}

func TestChunkRetryAndRangeValidation(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(502)
			return
		}
		w.Header().Set("Content-Range", "bytes 2-4/6")
		w.WriteHeader(206)
		fmt.Fprint(w, "cde")
	}))
	defer server.Close()
	client := NewDownloadClient()
	defer client.client.Close()
	f, err := os.Create(filepath.Join(t.TempDir(), "chunk"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := client.downloadChunk(server.URL, f, chunkRange{2, 4}); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatalf("requests=%d", calls.Load())
	}
}

func TestChunkedDownload(t *testing.T) {
	content := strings.Repeat("abcdef", 1024)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "mod.jar", time.Time{}, strings.NewReader(content))
	}))
	defer server.Close()
	client := NewDownloadClient()
	defer client.client.Close()
	path := filepath.Join(t.TempDir(), "mod.jar")
	if err := client.ChunkedDownloadWithOptions(DownloadOption{URL: server.URL, FilePath: path, ChunkSize: 1024}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != content {
		t.Fatalf("invalid file, error=%v", err)
	}
}
