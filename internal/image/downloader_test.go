package image

import (
	"net/http"
	"testing"
)

func TestDownloader_Download_InvalidURL(t *testing.T) {
	d := &Downloader{
		MaxSizeBytes: 5 * 1024 * 1024,
		AllowedTypes: map[string]bool{
			"image/jpeg": true,
			"image/png":  true,
			"image/webp": true,
		},
		HTTPClient: http.DefaultClient,
	}

	result := d.Download("not-a-valid-url")
	if result.Error == nil {
		t.Fatal("expected error for invalid URL")
	}
}

func TestDownloader_AllowedContentTypes(t *testing.T) {
	d := &Downloader{
		AllowedTypes: map[string]bool{
			"image/jpeg": true,
			"image/png":  true,
			"image/webp": true,
		},
	}

	types := d.AllowedContentTypes()
	if len(types) == 0 {
		t.Fatal("allowed types should not be empty")
	}
}

func TestDetectContentType_JPEG(t *testing.T) {
	data := []byte{0xFF, 0xD8, 0xFF, 0xE0}
	ct := DetectContentType(data)
	if ct != "image/jpeg" {
		t.Fatalf("expected image/jpeg, got %s", ct)
	}
}

func TestDetectContentType_PNG(t *testing.T) {
	data := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}
	ct := DetectContentType(data)
	if ct != "image/png" {
		t.Fatalf("expected image/png, got %s", ct)
	}
}

func TestDetectContentType_Unknown(t *testing.T) {
	data := []byte{0x00, 0x01, 0x02, 0x03}
	ct := DetectContentType(data)
	if ct != "application/octet-stream" {
		t.Fatalf("expected application/octet-stream, got %s", ct)
	}
}

func TestDetectContentType_TooShort(t *testing.T) {
	data := []byte{0xFF, 0xD8}
	ct := DetectContentType(data)
	if ct != "application/octet-stream" {
		t.Fatalf("expected application/octet-stream for short data, got %s", ct)
	}
}
