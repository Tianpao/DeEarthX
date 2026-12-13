package utils

import (
	"archive/zip"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

// FileExtractor scans a directory for .jar files and extracts metadata.
type FileExtractor struct {
	modsPath string
}

func NewFileExtractor(modsPath string) *FileExtractor {
	if !filepath.IsAbs(modsPath) {
		abs, _ := filepath.Abs(modsPath)
		modsPath = abs
	}
	return &FileExtractor{modsPath: modsPath}
}

// ExtractFilesInfo scans all .jar files and extracts SHA1, MurmurHash2, mixin configs, and mod metadata.
func (fe *FileExtractor) ExtractFilesInfo() ([]FileInfo, error) {
	return fe.ExtractFilesInfoWithProgress(nil)
}

func (fe *FileExtractor) ExtractFilesInfoWithProgress(progress func(current, total int, name string)) ([]FileInfo, error) {
	return fe.ExtractFilesInfoWithScan(progress, nil)
}

// ExtractFilesInfoWithScan reports the input count from the same directory scan.
func (fe *FileExtractor) ExtractFilesInfoWithScan(progress func(current, total int, name string), scanned func(int)) ([]FileInfo, error) {
	jarFiles, err := fe.getJarFiles()
	if scanned != nil {
		scanned(len(jarFiles))
	}
	if err != nil {
		return nil, err
	}

	slog.Info("FileExtractor: found jar files", "count", len(jarFiles))

	files := make([]FileInfo, 0, len(jarFiles))
	for i, jarFilename := range jarFiles {
		if progress != nil {
			progress(i, len(jarFiles), jarFilename)
		}
		fullPath := filepath.Join(fe.modsPath, jarFilename)

		fileData, err := os.ReadFile(fullPath)
		if err != nil {
			slog.Error("error reading file", "file", fullPath, "error", err)
			continue
		}

		h := sha1.Sum(fileData)
		files = append(files, FileInfo{
			Filename: fullPath,
			Hash:     hex.EncodeToString(h[:]),
			Murmur2:  MurmurHash2(fileData),
			Mixins:   extractMixins(fileData),
			Infos:    extractModInfo(fileData),
		})
	}
	if progress != nil {
		progress(len(jarFiles), len(jarFiles), "模组信息提取完成")
	}

	return files, nil
}

func (fe *FileExtractor) getJarFiles() ([]string, error) {
	if err := os.MkdirAll(fe.modsPath, 0o755); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(fe.modsPath)
	if err != nil {
		return nil, err
	}
	var jars []string
	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".jar") {
			jars = append(jars, e.Name())
		}
	}
	return jars, nil
}

func readZipEntry(f *zip.File) ([]byte, error) {
	if f.UncompressedSize64 > maxZipEntryBytes {
		return nil, fmt.Errorf("ZIP 条目超过 %d 字节上限: %s", maxZipEntryBytes, f.Name)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	b, err := io.ReadAll(io.LimitReader(rc, maxZipEntryBytes+1))
	if len(b) > maxZipEntryBytes {
		return nil, fmt.Errorf("ZIP 条目超过解压上限: %s", f.Name)
	}
	return b, err
}

const maxZipEntryBytes = 8 << 20
const maxMixinBytesPerConfig = 32 << 20
