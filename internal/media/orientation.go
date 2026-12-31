package media

import (
	"bytes"
	"encoding/binary"
	"image"
)

// Orientation is the EXIF value from 1 to 8 that tells how to turn the stored pixels.
type Orientation int

// AsStored does not turn the pixels.
const AsStored Orientation = 1

const orientationTag = 0x0112

// ReadOrientation returns AsStored for a file without the EXIF value. Browsers use this value when they show a photo.
func ReadOrientation(content []byte) Orientation {
	if !bytes.HasPrefix(content, []byte{0xff, 0xd8}) {
		return AsStored
	}
	// Each segment has the mark 0xff, its type and its length, which includes the two bytes of the length.
	for rest := content[2:]; len(rest) >= 4 && rest[0] == 0xff && rest[1] != 0xda; {
		end := 2 + int(binary.BigEndian.Uint16(rest[2:]))
		if end < 4 || end > len(rest) {
			break
		}
		if exif, ok := bytes.CutPrefix(rest[4:end], []byte("Exif\x00\x00")); ok && rest[1] == 0xe1 {
			return exifOrientation(exif)
		}
		rest = rest[end:]
	}
	return AsStored
}

func exifOrientation(exif []byte) Orientation {
	var order binary.ByteOrder = binary.LittleEndian
	if bytes.HasPrefix(exif, []byte("MM")) {
		order = binary.BigEndian
	}
	if len(exif) < 8 {
		return AsStored
	}
	start := int64(order.Uint32(exif[4:]))
	if start+2 > int64(len(exif)) {
		return AsStored
	}
	entries := exif[start+2:]
	for range order.Uint16(exif[start:]) {
		if len(entries) < 12 {
			break
		}
		if order.Uint16(entries) == orientationTag {
			if value := Orientation(order.Uint16(entries[8:])); value >= 1 && value <= 8 {
				return value
			}
			break
		}
		entries = entries[12:]
	}
	return AsStored
}

// isTurned is true if the width and the height change places.
func (o Orientation) isTurned() bool { return o >= 5 }

func (o Orientation) apply(stored *image.RGBA) *image.RGBA {
	if o == AsStored {
		return stored
	}
	size := stored.Bounds().Size()
	right, bottom := size.X-1, size.Y-1
	if o.isTurned() {
		size.X, size.Y = size.Y, size.X
	}
	result := image.NewRGBA(image.Rectangle{Max: size})
	for y := range size.Y {
		for x := range size.X {
			from := image.Point{X: x, Y: y}
			switch o {
			case 2:
				from = image.Point{X: right - x, Y: y}
			case 3:
				from = image.Point{X: right - x, Y: bottom - y}
			case 4:
				from = image.Point{X: x, Y: bottom - y}
			case 5:
				from = image.Point{X: y, Y: x}
			case 6:
				from = image.Point{X: y, Y: bottom - x}
			case 7:
				from = image.Point{X: right - y, Y: bottom - x}
			case 8:
				from = image.Point{X: right - y, Y: x}
			}
			result.SetRGBA(x, y, stored.RGBAAt(from.X, from.Y))
		}
	}
	return result
}
