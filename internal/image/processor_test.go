package image

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

func createTestJPEG(width, height int) []byte {
	var buf bytes.Buffer
	m := image.NewGray(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			m.Set(x, y, color.Gray{Y: 128})
		}
	}
	jpeg.Encode(&buf, m, &jpeg.Options{Quality: 50})
	return buf.Bytes()
}

func TestProcessor_Resize_TooSmall(t *testing.T) {
	proc := NewProcessor(400)

	smallJpeg := createTestJPEG(200, 100)
	result, err := proc.Resize(smallJpeg, "image/jpeg")
	if err != nil {
		t.Fatalf("resize should not fail for small image: %v", err)
	}

	if len(result) == 0 {
		t.Fatal("result should not be empty")
	}
}

func TestProcessor_Resize_Large(t *testing.T) {
	proc := NewProcessor(400)

	largeJpeg := createTestJPEG(1200, 800)
	result, err := proc.Resize(largeJpeg, "image/jpeg")
	if err != nil {
		t.Fatalf("resize failed: %v", err)
	}

	if len(result) == 0 {
		t.Fatal("result should not be empty")
	}

	ct := DetectContentType(result)
	if ct != "image/jpeg" {
		t.Fatalf("expected image/jpeg, got %s", ct)
	}
}

func TestProcessor_Resize_UnsupportedType(t *testing.T) {
	proc := NewProcessor(400)

	result, err := proc.Resize([]byte{0xFF, 0xD8, 0xFF}, "image/bmp")
	if err != nil {
		t.Fatalf("unsupported type should return original data, not error: %v", err)
	}

	if len(result) == 0 {
		t.Fatal("result should return original data")
	}
}

func TestProcessor_Resize_InvalidImage(t *testing.T) {
	proc := NewProcessor(400)

	_, err := proc.Resize([]byte{0xFF, 0xD8, 0xFF}, "image/jpeg")
	if err == nil {
		t.Fatal("expected error for invalid JPEG data")
	}
}
