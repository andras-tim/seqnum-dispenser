// Package icon draws the tray icon in code, so the repo carries no binary image files.
//
// The glyph is a "#" (a number sign) on a transparent background: black for the macOS template icon (the menu
// bar recolors it for light and dark), white with a dark outline for the Windows tray.
package icon

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
)

// Style selects the colors of the glyph.
type Style int

const (
	Template Style = iota // black, macOS template image
	Light                 // white glyph with a dark outline, for a dark or light Windows taskbar
	Error                 // like Light, with a red mark: the last request failed
)

// inside reports whether (x, y) in a unit square is on the "#" glyph.
func inside(x, y, stroke float64) bool {
	near := func(v, at float64) bool { return v >= at-stroke/2 && v <= at+stroke/2 }
	// two slanted verticals and two horizontals
	const slant = 0.12
	if y >= 0.08 && y <= 0.92 {
		dx := slant * (0.5 - y)
		if near(x, 0.36+dx) || near(x, 0.64+dx) {
			return true
		}
	}
	if x >= 0.12 && x <= 0.88 && (near(y, 0.36) || near(y, 0.64)) {
		return true
	}
	return false
}

// coverage is the share of a pixel on the glyph (4x4 supersampling, for smooth edges).
func coverage(px, py, size int, stroke float64) float64 {
	hits := 0
	for sy := 0; sy < 4; sy++ {
		for sx := 0; sx < 4; sx++ {
			x := (float64(px) + (float64(sx)+0.5)/4) / float64(size)
			y := (float64(py) + (float64(sy)+0.5)/4) / float64(size)
			if inside(x, y, stroke) {
				hits++
			}
		}
	}
	return float64(hits) / 16
}

// Image draws the icon at size x size pixels.
func Image(size int, style Style) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			switch style {
			case Template:
				if a := coverage(px, py, size, 0.16); a > 0 {
					img.SetNRGBA(px, py, color.NRGBA{0, 0, 0, uint8(a * 255)})
				}
			default:
				outline := coverage(px, py, size, 0.26)
				fill := coverage(px, py, size, 0.14)
				if outline > 0 {
					img.SetNRGBA(px, py, color.NRGBA{30, 30, 30, uint8(outline * 255)})
				}
				if fill > 0 {
					c := uint8(255 - (255-30)*(1-fill))
					img.SetNRGBA(px, py, color.NRGBA{c, c, c, uint8(math.Max(outline, fill) * 255)})
				}
			}
		}
	}
	if style == Error {
		r := size / 4
		for py := size - r; py < size; py++ {
			for px := size - r; px < size; px++ {
				img.SetNRGBA(px, py, color.NRGBA{220, 38, 38, 255})
			}
		}
	}
	return img
}

// PNG encodes the icon as PNG.
func PNG(size int, style Style) []byte {
	var buf bytes.Buffer
	_ = png.Encode(&buf, Image(size, style))
	return buf.Bytes()
}

// ICO wraps PNG images of the given sizes into a Windows .ico (PNG entries, Windows Vista and later).
func ICO(style Style, sizes ...int) []byte {
	images := make([][]byte, len(sizes))
	for i, s := range sizes {
		images[i] = PNG(s, style)
	}
	var buf bytes.Buffer
	le := binary.LittleEndian
	_ = binary.Write(&buf, le, [3]uint16{0, 1, uint16(len(sizes))})
	offset := 6 + 16*len(sizes)
	for i, s := range sizes {
		dim := uint8(s)
		if s >= 256 {
			dim = 0 // 0 means 256
		}
		_ = binary.Write(&buf, le, struct {
			W, H, Colors, Reserved uint8
			Planes, BitCount       uint16
			Size, Offset           uint32
		}{dim, dim, 0, 0, 1, 32, uint32(len(images[i])), uint32(offset)})
		offset += len(images[i])
	}
	for _, img := range images {
		buf.Write(img)
	}
	return buf.Bytes()
}
