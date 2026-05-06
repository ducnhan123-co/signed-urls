package image

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"math"

	"golang.org/x/image/draw"
)

type Processor struct {
	targetWidth int
}

func NewProcessor(targetWidth int) *Processor {
	return &Processor{targetWidth: targetWidth}
}

func (p *Processor) Resize(data []byte, contentType string) ([]byte, error) {
	var srcImg image.Image
	var decodeErr error

	switch contentType {
	case "image/jpeg", "image/jpg":
		srcImg, decodeErr = jpeg.Decode(bytes.NewReader(data))
	case "image/png":
		srcImg, decodeErr = png.Decode(bytes.NewReader(data))
	default:
		return data, nil
	}

	if decodeErr != nil {
		return nil, fmt.Errorf("decode image failed: %w", decodeErr)
	}

	srcBounds := srcImg.Bounds()
	srcWidth := srcBounds.Dx()
	srcHeight := srcBounds.Dy()

	if srcWidth <= p.targetWidth {
		return data, nil
	}

	ratio := float64(srcHeight) / float64(srcWidth)
	newWidth := p.targetWidth
	newHeight := int(math.Round(float64(newWidth) * ratio))

	dstImg := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))
	draw.CatmullRom.Scale(dstImg, dstImg.Bounds(), srcImg, srcBounds, draw.Over, nil)

	var buf bytes.Buffer
	encodeErr := jpeg.Encode(&buf, dstImg, &jpeg.Options{Quality: 85})
	if encodeErr != nil {
		return nil, fmt.Errorf("encode image failed: %w", encodeErr)
	}

	return buf.Bytes(), nil
}
