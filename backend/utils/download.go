package utils

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"resty.dev/v3"
)

const (
	DefaultChunkSize       int64 = 5 * 1024 * 1024 // 5 MB (fallback only; dynamic sizing is the default)
	DefaultConcurrency     int   = 4               // per-file chunk concurrency
	DefaultFileConcurrency int   = 16
	WFileConcurrency       int   = 16 // file-level concurrency
	MaxChunkRetries        int   = 3
	MaxFileRetries         int   = 3
)

type DownloadOption struct {
	URL          string
	FileSize     int64 // Known manifest size; small files do not need a HEAD probe.
	FilePath     string
	ExpectedHash string
	UseChunked   bool  // 启用单文件分片多线程下载
	ChunkSize    int64 // 分片大小（字节），默认 5MB
	Concurrency  int   // 单文件分片并发数，默认 4
}

func NewDownloadClient() *DownloadClient {
	// Reuse TCP/TLS connections. HTTP/2 multiplexes concurrent streams, rather
	// than serializing them; disabling keep-alives adds a handshake per request.
	client := resty.NewWithTransportSettings(&resty.TransportSettings{
		MaxIdleConns:          128,
		MaxIdleConnsPerHost:   32,
		MaxConnsPerHost:       32,
		ResponseHeaderTimeout: 20 * time.Second,
	}).
		SetHeader("User-Agent", "DeEarthX").
		SetHeader("Accept-Encoding", "identity").
		SetRetryCount(0). // Retries include body reads and validation below.
		SetTimeout(120 * time.Second)
	return &DownloadClient{
		client: client,
	}
}

type DownloadClient struct {
	client *resty.Client
}

// Download downloads a file from url to filePath with a single connection.
// Optionally verifies SHA1 hash after download.
func (dc *DownloadClient) Download(url, filePath string, expectedHash ...string) error {
	return retryDownload(filePath, MaxFileRetries, func() error {
		return dc.downloadOnce(url, filePath, expectedHash...)
	})
}

// DownloadSHA256 downloads a file with a project-specific user agent and an optional SHA-256 checksum.
func (dc *DownloadClient) DownloadSHA256(url, filePath, checksum, userAgent string) error {
	return retryDownload(filePath, MaxFileRetries, func() error {
		return dc.downloadVerified(url, filePath, userAgent, func(path string) error {
			if checksum == "" {
				return nil
			}
			file, err := os.Open(path)
			if err != nil {
				return err
			}
			defer file.Close()
			hash := sha256.New()
			if _, err := io.Copy(hash, file); err != nil {
				return err
			}
			if !strings.EqualFold(hex.EncodeToString(hash.Sum(nil)), checksum) {
				return fmt.Errorf("SHA-256 verification failed for %s", filePath)
			}
			return nil
		})
	})
}

type downloadStatusError struct {
	code       int
	retryAfter string
}

func (e *downloadStatusError) Error() string { return fmt.Sprintf("HTTP %d", e.code) }

func retryDownload(name string, attempts int, fn func() error) error {
	var err error
	for attempt := 0; attempt < attempts; attempt++ {
		err = fn()
		if err == nil {
			return nil
		}
		var status *downloadStatusError
		if errors.As(err, &status) && status.code < 500 && status.code != 408 && status.code != 429 {
			return err
		}
		if attempt+1 == attempts {
			break
		}
		wait := time.Duration(1<<uint(attempt)) * time.Second
		if status != nil {
			if seconds, parseErr := strconv.Atoi(status.retryAfter); parseErr == nil && seconds > 0 {
				wait = time.Duration(seconds) * time.Second
			} else if at, parseErr := http.ParseTime(status.retryAfter); parseErr == nil && time.Until(at) > wait {
				wait = time.Until(at)
			}
		}
		if wait > time.Minute {
			wait = time.Minute
		}
		slog.Warn("download retry", "file", filepath.Base(name), "attempt", attempt+2, "max", attempts, "backoff", wait, "error", err)
		time.Sleep(wait)
	}
	return fmt.Errorf("%s failed after %d attempts: %w", name, attempts, err)
}

func (dc *DownloadClient) downloadOnce(url, filePath string, expectedHash ...string) error {
	return dc.downloadVerified(url, filePath, "", func(path string) error {
		if len(expectedHash) > 0 && expectedHash[0] != "" && !VerifySHA1(path, expectedHash[0]) {
			return fmt.Errorf("SHA1 verification failed for %s", filePath)
		}
		return nil
	})
}

func (dc *DownloadClient) downloadVerified(url, filePath, userAgent string, verify func(string) error) error {
	started := time.Now()
	// Ensure parent directory exists
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	// Download to temp file first
	tmpPath := filePath + ".downloading"
	// Clean up any stale temp file from a previous interrupted download
	os.Remove(tmpPath)

	request := dc.client.R().SetResponseDoNotParse(true)
	if userAgent != "" {
		request.SetHeader("User-Agent", userAgent)
	}
	resp, err := request.Get(url)
	if err != nil {
		return fmt.Errorf("download failed for %s: %w", url, err)
	}
	if resp.Body == nil {
		return fmt.Errorf("download failed for %s: empty response body", url)
	}
	defer resp.Body.Close()
	if resp.StatusCode() != http.StatusOK {
		return &downloadStatusError{code: resp.StatusCode(), retryAfter: resp.Header().Get("Retry-After")}
	}

	// Stream the body straight to disk instead of buffering the whole file in memory
	// (resp.Bytes() would hold e.g. a 77MB file in RAM all at once).
	f, err := os.Create(tmpPath)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %w", tmpPath, err)
	}
	written, copyErr := io.Copy(f, resp.Body)
	if copyErr != nil {
		f.Close()
		os.Remove(tmpPath) // clean up partial file on write failure
		finalURL := url
		expectedLength := int64(-1)
		if resp.RawResponse != nil {
			expectedLength = resp.RawResponse.ContentLength
		}
		if resp.RawResponse != nil && resp.RawResponse.Request != nil && resp.RawResponse.Request.URL != nil {
			finalURL = resp.RawResponse.Request.URL.String()
		}
		return fmt.Errorf("download transfer failed for %s (source=%s final=%s received=%d expected=%d elapsed=%s): %w",
			tmpPath, url, finalURL, written, expectedLength, time.Since(started).Round(time.Millisecond), copyErr)
	}
	if err := f.Close(); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("failed to close file %s: %w", tmpPath, err)
	}

	if err := verify(tmpPath); err != nil {
		os.Remove(tmpPath)
		return err
	}

	// Atomic rename
	if err := os.Rename(tmpPath, filePath); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("failed to rename temp file: %w", err)
	}

	return nil
}

func (dc *DownloadClient) downloadOption(opt DownloadOption) error {
	if opt.UseChunked {
		return dc.ChunkedDownloadWithOptions(opt)
	}
	return dc.Download(opt.URL, opt.FilePath, opt.ExpectedHash)
}

// FastDownload downloads multiple files concurrently with bounded concurrency.
// UseChunked selects range downloads for large files.
func FastDownload(items []DownloadOption) error {
	return downloadBatch(items, nil, DefaultFileConcurrency, "fastdownload")
}

// WFastDownload uses the same scheduler, with optional serialized progress.
func WFastDownload(items []DownloadOption, progressFn func(total, completed int, name string)) error {
	return downloadBatch(items, progressFn, WFileConcurrency, "wfastdownload")
}

func downloadBatch(items []DownloadOption, progressFn func(int, int, string), concurrency int, label string) error {
	if progressFn != nil {
		progressFn(len(items), 0, "")
	}
	if len(items) == 0 {
		return nil
	}
	client := NewDownloadClient()
	defer client.client.Close()
	var wg sync.WaitGroup
	var mu sync.Mutex
	completed := 0
	errCh := make(chan error, len(items))
	sem := make(chan struct{}, concurrency)
	slog.Info("batch download starting", "files", len(items), "maxConcurrency", concurrency, "entry", label)
	for _, item := range items {
		wg.Add(1)
		go func(opt DownloadOption) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			if err := client.downloadOption(opt); err != nil {
				slog.Error("batch download failed", "file", filepath.Base(opt.FilePath), "error", err)
				errCh <- err
				return
			}
			mu.Lock()
			completed++
			slog.Info("batch download complete", "file", filepath.Base(opt.FilePath), "completed", completed, "total", len(items))
			if progressFn != nil {
				progressFn(len(items), completed, opt.FilePath)
			}
			mu.Unlock()
		}(item)
	}
	wg.Wait()
	close(errCh)
	var failures []error
	for err := range errCh {
		failures = append(failures, err)
	}
	if len(failures) > 0 {
		return fmt.Errorf("%s completed with %d errors: %v", label, len(failures), failures[0])
	}
	return nil
}

// CalculateSHA1 computes the SHA1 hash of a file and returns it as a lowercase hex string.
func CalculateSHA1(filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha1.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

// VerifySHA1 checks whether a file's SHA1 hash matches the expected value.
func VerifySHA1(filePath, expectedHash string) bool {
	hash, err := CalculateSHA1(filePath)
	if err != nil {
		return false
	}
	return strings.EqualFold(hash, expectedHash)
}

// firstOrEmpty returns the first string or empty string.
func firstOrEmpty(ss []string) string {
	if len(ss) > 0 {
		return ss[0]
	}
	return ""
}
