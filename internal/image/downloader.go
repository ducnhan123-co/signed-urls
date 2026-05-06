package image

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"go-crawl/internal/config"
)

type Downloader struct {
	MaxSizeBytes  int64
	Timeout       time.Duration
	AllowedTypes  map[string]bool
	HTTPClient    *http.Client
}

func NewDownloader(cfg *config.ImageConfig) *Downloader {
	return &Downloader{
		MaxSizeBytes: int64(cfg.MaxSizeMB) * 1024 * 1024,
		Timeout:      time.Duration(cfg.TimeoutSeconds) * time.Second,
		AllowedTypes: map[string]bool{
			"image/jpeg":  true,
			"image/png":   true,
			"image/webp":  true,
			"image/jpg":   true,
		},
		HTTPClient: &http.Client{
			Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second,
		},
	}
}

type DownloadResult struct {
	Data        []byte
	ContentType string
	Error       error
}

func (d *Downloader) Download(url string) *DownloadResult {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return &DownloadResult{Error: fmt.Errorf("invalid URL: %w", err)}
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; NewsCrawlBot/1.0)")

	resp, err := d.HTTPClient.Do(req)
	if err != nil {
		return &DownloadResult{Error: fmt.Errorf("download failed: %w", err)}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return &DownloadResult{Error: fmt.Errorf("HTTP %d", resp.StatusCode)}
	}

	contentType := strings.TrimSpace(strings.ToLower(resp.Header.Get("Content-Type")))
	if ct, _, _ := strings.Cut(contentType, ";"); ct != "" {
		contentType = ct
	}
	if !d.AllowedTypes[contentType] {
		return &DownloadResult{Error: fmt.Errorf("unsupported content-type: %s", contentType)}
	}

	limited := io.LimitReader(resp.Body, d.MaxSizeBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return &DownloadResult{Error: fmt.Errorf("read failed: %w", err)}
	}

	if int64(len(data)) > d.MaxSizeBytes {
		return &DownloadResult{Error: fmt.Errorf("file too large: exceeds %d MB", d.MaxSizeBytes/(1024*1024))}
	}

	return &DownloadResult{
		Data:        data,
		ContentType: contentType,
		Error:       nil,
	}
}

func (d *Downloader) DownloadBytes(url string) ([]byte, string, error) {
	result := d.Download(url)
	if result.Error != nil {
		return nil, "", result.Error
	}
	return result.Data, result.ContentType, nil
}

func (d *Downloader) AllowedContentTypes() []string {
	types := make([]string, 0, len(d.AllowedTypes))
	for k := range d.AllowedTypes {
		types = append(types, k)
	}
	return types
}

func DetectContentType(data []byte) string {
	if len(data) < 4 {
		return "application/octet-stream"
	}

	if bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}) {
		return "image/jpeg"
	}
	if bytes.HasPrefix(data, []byte{0x89, 0x50, 0x4E, 0x47}) {
		return "image/png"
	}
	if bytes.HasPrefix(data, []byte{0x52, 0x49, 0x46, 0x46}) && bytes.Contains(data[8:], []byte{0x57, 0x45, 0x42, 0x50}) {
		return "image/webp"
	}
	return "application/octet-stream"
}
