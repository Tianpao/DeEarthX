package utils

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
)

// ChunkedDownload uses parallel ranges when supported and falls back to a
// single connection otherwise.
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
