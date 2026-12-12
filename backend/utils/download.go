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

// ChunkedDownload downloads a single file using parallel range requests.
// It first sends a HEAD request to check if the server supports Range requests.
// If not, it falls back to a simple single-connection download.
func (dc *DownloadClient) ChunkedDownload(url, filePath string, expectedHash ...string) error {
	return dc.ChunkedDownloadWithOptions(DownloadOption{
		URL:          url,
		FilePath:     filePath,
		ExpectedHash: firstOrEmpty(expectedHash),
		UseChunked:   true,
		ChunkSize:    DefaultChunkSize,
		Concurrency:  DefaultConcurrency,
	})
}

// ChunkedDownloadWithOptions downloads a file with full control over chunked settings.
func (dc *DownloadClient) ChunkedDownloadWithOptions(opts DownloadOption) error {
	url := opts.URL
	filePath := opts.FilePath
	expectedHash := opts.ExpectedHash
	if opts.FileSize > 0 && chunkCount(opts.FileSize) == 1 {
		return dc.Download(url, filePath, expectedHash)
	}

	// Ensure parent directory exists
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	// Resolve redirects first with a HEAD (no Range). Some CDNs return 404 for Range
	// requests on the redirecting host but DO support them on the final host — e.g.
	// edge.forgecdn.net 404s on Range but redirects to mediafilez.forgecdn.net, which
	// serves byte ranges. So we must use the resolved final URL for the range GETs.
	headResp, err := dc.client.R().Head(url)
	if headResp != nil && headResp.Body != nil {
		defer headResp.Body.Close()
	}
	if err != nil {
		// HEAD failed, fall back to simple download
		return dc.Download(url, filePath, expectedHash)
	}
	if headResp.StatusCode() >= 400 {
		return dc.Download(url, filePath, expectedHash)
	}
	// Re-point url at the final host after redirects (the one that actually serves ranges).
	if rr := headResp.RawResponse; rr != nil && rr.Request != nil && rr.Request.URL != nil {
		url = rr.Request.URL.String()
	}

	acceptRanges := headResp.Header().Get("Accept-Ranges")
	contentLengthStr := headResp.Header().Get("Content-Length")
	if acceptRanges != "bytes" || contentLengthStr == "" {
		slog.Debug("chunked download skipped, server does not support Range",
			"file", filepath.Base(filePath),
		)
		return dc.Download(url, filePath, expectedHash)
	}

	fileSize, err := strconv.ParseInt(contentLengthStr, 10, 64)
	if err != nil || fileSize <= 0 {
		return dc.Download(url, filePath, expectedHash)
	}

	// Determine chunk concurrency
	concurrency := opts.Concurrency
	if concurrency <= 0 {
		concurrency = DefaultConcurrency
	}

	// An explicit ChunkSize wins; otherwise reserve range requests for large files.
	chunkSize := opts.ChunkSize
	if chunkSize > 0 {
		if fileSize <= chunkSize {
			slog.Debug("chunked download skipped, using simple download",
				"file", filepath.Base(filePath),
				"size", fileSize,
				"chunkSize", chunkSize,
			)
			return dc.Download(url, filePath, expectedHash)
		}
	} else {
		n := chunkCount(fileSize)
		if n <= 1 {
			slog.Debug("chunked download skipped, file too small",
				"file", filepath.Base(filePath),
				"size", fileSize,
			)
			return dc.Download(url, filePath, expectedHash)
		}
		chunkSize = fileSize / int64(n)
	}

	// Calculate chunks
	var chunks []chunkRange
	for offset := int64(0); offset < fileSize; offset += chunkSize {
		end := offset + chunkSize - 1
		if end >= fileSize {
			end = fileSize - 1
		}
		chunks = append(chunks, chunkRange{start: offset, end: end})
	}

	slog.Info("chunked download started",
		"file", filepath.Base(filePath),
		"size", fileSize,
		"chunks", len(chunks),
		"concurrency", concurrency,
	)

	// Create temp file and pre-allocate
	tmpPath := filePath + ".downloading"
	// Clean up any stale temp file from a previous interrupted download
	os.Remove(tmpPath)

	f, err := os.Create(tmpPath)
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	if err := f.Truncate(fileSize); err != nil {
		f.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("failed to allocate file: %w", err)
	}

	// Download chunks in parallel with bounded concurrency
	var wg sync.WaitGroup
	errCh := make(chan error, len(chunks))
	sem := make(chan struct{}, concurrency)

	for i, chunk := range chunks {
		wg.Add(1)
		go func(idx int, cr chunkRange) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			if err := dc.downloadChunk(url, f, cr); err != nil {
				errCh <- fmt.Errorf("chunk %d (%d-%d) failed: %w", idx, cr.start, cr.end, err)
			}
		}(i, chunk)
	}

	wg.Wait()
	close(errCh)

	// Check for chunk errors
	var errors []error
	for err := range errCh {
		errors = append(errors, err)
	}

	closeErr := f.Close()
	if closeErr != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("failed to close download: %w", closeErr)
	}

	if len(errors) > 0 {
		os.Remove(tmpPath)
		slog.Warn("chunked download failed, falling back to simple download",
			"file", filepath.Base(filePath),
			"chunkErrors", len(errors),
		)
		return dc.Download(url, filePath, expectedHash)
	}

	// Verify SHA1 if provided
	if expectedHash != "" {
		if !VerifySHA1(tmpPath, expectedHash) {
			os.Remove(tmpPath)
			return dc.Download(url, filePath, expectedHash)
		}
	}

	// Atomic rename
	if err := os.Rename(tmpPath, filePath); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("failed to rename temp file: %w", err)
	}

	return nil
}

// chunkRange represents a byte range for a download chunk.
type chunkRange struct {
	start int64
	end   int64
}

// Small mods benefit from file-level concurrency, not extra range round trips.
func chunkCount(size int64) int {
	switch {
	case size <= 8*1024*1024:
		return 1
	case size < 32*1024*1024:
		return 2
	default:
		return 4
	}
}

// downloadChunk downloads a single chunk with retries and 429 backoff.
func (dc *DownloadClient) downloadChunk(url string, f *os.File, cr chunkRange) error {
	rangeHeader := fmt.Sprintf("bytes=%d-%d", cr.start, cr.end)

	return retryDownload(rangeHeader, MaxChunkRetries, func() error {
		resp, err := dc.client.R().
			SetResponseDoNotParse(true).
			SetHeader("Range", rangeHeader).
			Get(url)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode() != http.StatusPartialContent {
			return &downloadStatusError{code: resp.StatusCode(), retryAfter: resp.Header().Get("Retry-After")}
		}
		var start, end, total int64
		if _, err := fmt.Sscanf(resp.Header().Get("Content-Range"), "bytes %d-%d/%d", &start, &end, &total); err != nil || start != cr.start || end != cr.end || total <= end {
			return fmt.Errorf("invalid Content-Range: %q", resp.Header().Get("Content-Range"))
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, cr.end-cr.start+2))
		if err != nil {
			return err
		}
		if int64(len(data)) != cr.end-cr.start+1 {
			return fmt.Errorf("chunk size mismatch: expected %d, got %d", cr.end-cr.start+1, len(data))
		}

		// Write at the correct offset
		if _, err := f.WriteAt(data, cr.start); err != nil {
			return fmt.Errorf("write at offset %d failed: %w", cr.start, err)
		}

		return nil
	})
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
	if len(items) == 0 {
		return nil
	}

	client := NewDownloadClient()
	defer client.client.Close()

	var wg sync.WaitGroup
	errCh := make(chan error, len(items))
	sem := make(chan struct{}, DefaultFileConcurrency)

	slog.Info("FastDownload starting",
		"files", len(items),
		"maxConcurrency", DefaultFileConcurrency,
	)

	for _, item := range items {
		wg.Add(1)
		go func(opt DownloadOption) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			slog.Debug("FastDownload: file started",
				"file", filepath.Base(opt.FilePath),
			)

			err := client.downloadOption(opt)
			if err != nil {
				slog.Error("FastDownload: file failed",
					"file", filepath.Base(opt.FilePath),
					"error", err,
				)
				errCh <- err
			} else {
				slog.Info("FastDownload: file done",
					"file", filepath.Base(opt.FilePath),
				)
			}
		}(item)
	}

	wg.Wait()
	close(errCh)

	var errors []error
	for err := range errCh {
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return fmt.Errorf("fastdownload completed with %d errors: %v", len(errors), errors[0])
	}

	return nil
}

// WFastDownload downloads multiple files concurrently with progress reporting and chunked download support.
// progressFn is called each time a file completes: progressFn(total, completed, filePath)
// UseChunked is opt-in; small files use a single GET when their size is known.
func WFastDownload(items []DownloadOption, progressFn func(total, completed int, name string)) error {
	if progressFn != nil {
		progressFn(len(items), 0, "")
	}
	if len(items) == 0 {
		return nil
	}

	client := NewDownloadClient()
	defer client.client.Close()

	var mu sync.Mutex
	completed := 0
	total := len(items)

	var wg sync.WaitGroup
	errCh := make(chan error, len(items))
	sem := make(chan struct{}, WFileConcurrency)

	slog.Info("WFastDownload starting",
		"files", total,
		"maxConcurrency", WFileConcurrency,
	)

	for _, item := range items {
		wg.Add(1)
		go func(opt DownloadOption) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			slog.Debug("WFastDownload: file started",
				"file", filepath.Base(opt.FilePath),
				"active", len(sem),
			)

			err := client.downloadOption(opt)

			if err != nil {
				slog.Error("WFastDownload: file failed",
					"file", filepath.Base(opt.FilePath),
					"error", err,
				)
				errCh <- err
			} else {
				mu.Lock()
				completed++
				slog.Info("WFastDownload: file done",
					"file", filepath.Base(opt.FilePath),
					"completed", completed,
					"total", total,
				)
				if progressFn != nil {
					progressFn(total, completed, opt.FilePath)
				}
				mu.Unlock()
			}
		}(item)
	}

	wg.Wait()
	close(errCh)

	var errors []error
	for err := range errCh {
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return fmt.Errorf("wfastdownload completed with %d errors: %v", len(errors), errors[0])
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
