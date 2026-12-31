package media

import (
	"bytes"
	"fmt"
	"image"
	"image/color/palette"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math"
	"strings"

	"golang.org/x/image/draw"
)

const jpegQuality = 82

// Limit is the largest size of a preview.
type Limit struct {
	side int
	// isShort is true if the limit is for the short side.
	isShort bool
}

var (
	// Medium is for a single image of an article.
	Medium = Limit{side: 1024}
	// Thumbnail is for a tile and for each photo of the forum.
	Thumbnail = Limit{side: 320, isShort: true}
)

// Image is an image file with its size in pixels, as a browser shows it.
type Image struct {
	Name          string
	Width, Height int
}

// Previews returns the smaller images for the limits, but does not make them. If an image is already small, it is its
// own preview. The name must be from ImageName.
func Previews(name string, content []byte, orientation Orientation, limits ...Limit) ([]Image, error) {
	config, format, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	width, height := config.Width, config.Height
	if orientation.isTurned() {
		width, height = height, width
	}
	hash, _, _ := strings.Cut(name, ".")
	previews := make([]Image, len(limits))
	isChecked := false
	for i, limit := range limits {
		side := max(width, height)
		if limit.isShort {
			side = min(width, height)
		}
		if side <= limit.side {
			previews[i] = Image{name, width, height}
			continue
		}
		if format == "png" && !isChecked {
			decoded, err := png.Decode(bytes.NewReader(content))
			if err != nil {
				return nil, fmt.Errorf("read %s: %w", name, err)
			}
			if isOpaque(decoded) {
				format = "jpeg"
			}
			isChecked = true
		}
		scale := float64(limit.side) / float64(side)
		previews[i] = Image{
			fmt.Sprintf("%s-%d.%s", hash, limit.side, format),
			max(1, int(math.Round(float64(width)*scale))), max(1, int(math.Round(float64(height)*scale))),
		}
	}
	return previews, nil
}

func isOpaque(img image.Image) bool {
	o, ok := img.(interface{ Opaque() bool })
	return ok && o.Opaque()
}

// Verify reads all pixels of an image. A damaged file can have a correct start.
func Verify(content []byte) error {
	_, _, err := image.Decode(bytes.NewReader(content))
	return err
}

// Resize makes a preview. The orientation must be the same as for Previews.
func Resize(content []byte, preview Image, orientation Orientation) ([]byte, error) {
	original, _, err := image.Decode(bytes.NewReader(content))
	if err != nil {
		return nil, err
	}
	width, height := preview.Width, preview.Height
	if orientation.isTurned() {
		width, height = height, width
	}
	smaller := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.CatmullRom.Scale(smaller, smaller.Bounds(), original, original.Bounds(), draw.Src, nil)
	smaller = orientation.apply(smaller)
	var b bytes.Buffer
	switch {
	case strings.HasSuffix(preview.Name, ".png"):
		err = png.Encode(&b, smaller)
	case strings.HasSuffix(preview.Name, ".gif"):
		colors := palette.Plan9
		if p, ok := original.(*image.Paletted); ok {
			colors = p.Palette
		}
		result := image.NewPaletted(smaller.Bounds(), colors)
		draw.FloydSteinberg.Draw(result, result.Bounds(), smaller, image.Point{})
		err = gif.Encode(&b, result, nil)
	default:
		err = jpeg.Encode(&b, smaller, &jpeg.Options{Quality: jpegQuality})
	}
	return b.Bytes(), err
}
