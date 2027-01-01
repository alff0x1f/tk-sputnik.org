package phpbb

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"

	"github.com/alff0x1f/tk-sputnik.org/internal/media"
)

// FalseImage is an image that the tests have in the list of the false images.
func FalseImage() []byte {
	var b bytes.Buffer
	if err := gif.Encode(&b, image.NewPaletted(image.Rect(0, 0, 13, 17), color.Palette{color.Black, color.White}), nil); err != nil {
		panic(err)
	}
	return b.Bytes()
}

func mustName(content []byte) string {
	name, err := media.ImageName(content)
	if err != nil {
		panic(err)
	}
	return name
}
