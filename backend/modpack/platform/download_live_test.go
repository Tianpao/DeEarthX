package platform

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dex/backend/utils"
)

// Opt-in real-world test: downloads data only, never installs or executes it.
// DEX_LIVE_MRPACK is a public .mrpack URL; DEX_LIVE_CONFIG is a config.json path.
func TestLiveModpackDownload(t *testing.T) {
	packURL := os.Getenv("DEX_LIVE_MRPACK")
	if packURL == "" {
		t.Skip("set DEX_LIVE_MRPACK to enable network download test")
	}
	configData, err := os.ReadFile(os.Getenv("DEX_LIVE_CONFIG"))
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Mirror struct {
			Mode string `json:"mcimirror"`
		} `json:"mirror"`
	}
	if err := json.Unmarshal(configData, &config); err != nil {
		t.Fatal(err)
	}
	mode := config.Mirror.Mode
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Get(packURL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("pack HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	var manifest map[string]any
	for _, file := range zr.File {
		if file.Name != "modrinth.index.json" {
			continue
		}
		r, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		err = json.NewDecoder(r).Decode(&manifest)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	if manifest == nil {
		t.Fatal("missing modrinth.index.json")
	}
	encoded, _ := json.Marshal(manifest)
	var typed modrinthManifest
	if err := json.Unmarshal(encoded, &typed); err != nil {
		t.Fatal(err)
	}
	var size int64
	count := 0
	for _, f := range typed.Files {
		if strings.HasSuffix(f.Path, ".zip") || len(f.Downloads) == 0 {
			continue
		}
		size += int64(f.FileSize)
		count++
	}
	dir := t.TempDir()
	t.Logf("pack=%v config=%s source=%s files=%d size=%.2f MiB", manifest["name"], os.Getenv("DEX_LIVE_CONFIG"), utils.GetMirrorUrls(mode).ModrinthDurl, count, float64(size)/(1<<20))
	start := time.Now()
	completed := 0
	var downloaded int64
	sizes := make(map[string]int64)
	for _, f := range typed.Files {
		sizes[filepath.Clean(filepath.Join(dir, f.Path))] = int64(f.FileSize)
	}
	err = NewModrinth(mode).DownloadFile(manifest, dir, func(total, done int, name string) {
		completed = done
		downloaded += sizes[filepath.Clean(name)]
		if done%10 == 0 || done == total {
			t.Logf("progress=%d/%d elapsed=%s last=%s", done, total, time.Since(start).Round(time.Millisecond), filepath.Base(name))
		}
	})
	elapsed := time.Since(start)
	t.Logf("RESULT completed=%d/%d downloaded=%.2f MiB elapsed=%s average=%.2f MiB/s error=%v", completed, count, float64(downloaded)/(1<<20), elapsed, float64(downloaded)/(1<<20)/elapsed.Seconds(), err)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range typed.Files {
		if strings.HasSuffix(f.Path, ".zip") || len(f.Downloads) == 0 {
			continue
		}
		path := filepath.Join(dir, f.Path)
		stat, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if stat.Size() != int64(f.FileSize) {
			t.Errorf("%s size=%d expected=%d", f.Path, stat.Size(), f.FileSize)
		}
		if hash := f.Hashes["sha1"]; hash != "" && !utils.VerifySHA1(path, hash) {
			t.Errorf("%s SHA1 mismatch", f.Path)
		}
	}
}
