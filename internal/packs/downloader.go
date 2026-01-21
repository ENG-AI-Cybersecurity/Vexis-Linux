package packs

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// Downloader handles pack downloads
type Downloader struct {
	cacheDir string
}

// NewDownloader creates a new pack downloader
func NewDownloader(cacheDir string) *Downloader {
	return &Downloader{cacheDir: cacheDir}
}

// Download downloads a pack from URL
func (d *Downloader) Download(ctx context.Context, url string) (string, error) {
	// Create cache directory
	if err := os.MkdirAll(d.cacheDir, 0755); err != nil {
		return "", err
	}

	// Create request with context
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download failed: %s", resp.Status)
	}

	// Generate filename
	filename := filepath.Base(url)
	destPath := filepath.Join(d.cacheDir, filename)

	// Create file
	f, err := os.Create(destPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	// Copy data
	if _, err := io.Copy(f, resp.Body); err != nil {
		return "", err
	}

	return destPath, nil
}
