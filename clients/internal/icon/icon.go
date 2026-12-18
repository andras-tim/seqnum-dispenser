// Package icon serves the tray and notification icons: PNG and SVG files made from the logo masters
// (assets/logo/*.svg) by make icons.
//
// The logo is a take-a-number ticket. The trays show the bare ticket in one color, matching the panel: a template
// image on macOS, white or black on Windows, a symbolic icon on Linux. The notifications and the app icons show
// it white on a red disc (gray on an error).
package icon

import (
	"bytes"
	"embed"
	"encoding/binary"
	"fmt"
	"image"
	"image/draw"
	"image/png"
)

//go:embed png/*.png svg/*.svg
var files embed.FS

// Style selects the master the icon comes from.
type Style int

const (
	Template Style = iota // the black ticket: the tray glyph
	Color                 // the ticket on a red disc: the notifications, the app icons
	Error                 // the ticket on a gray disc
)

// Sizes are the pixel sizes rendered for every style.
var Sizes = []int{16, 20, 24, 32, 48, 64}

var names = map[Style]string{Template: "template", Color: "color", Error: "error"}

// PNG returns the icon as PNG; it panics on a size that is not in Sizes, a programming error.
func PNG(size int, style Style) []byte {
	data, err := files.ReadFile(fmt.Sprintf("png/%s-%d.png", names[style], size))
	if err != nil {
		panic(err)
	}
	return data
}

// Image returns the icon decoded, as non-premultiplied RGBA.
func Image(size int, style Style) *image.NRGBA {
	src, err := png.Decode(bytes.NewReader(PNG(size, style)))
	if err != nil {
		panic(err)
	}
	img := image.NewNRGBA(src.Bounds())
	draw.Draw(img, img.Bounds(), src, src.Bounds().Min, draw.Src)
	return img
}

// ICO wraps PNG images of the given sizes into a Windows .ico (PNG entries, Windows Vista and later).
func ICO(style Style, sizes ...int) []byte {
	images := make([][]byte, len(sizes))
	for i, s := range sizes {
		images[i] = PNG(s, style)
	}
	return ico(sizes, images)
}

// MonoICO is ICO of the Mono glyph.
func MonoICO(white, dim bool, sizes ...int) []byte {
	images := make([][]byte, len(sizes))
	for i, s := range sizes {
		images[i] = Mono(s, white, dim)
	}
	return ico(sizes, images)
}

func ico(sizes []int, images [][]byte) []byte {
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

// Mono is the Template glyph in one color, for a tray that does not recolor icons itself: white for a dark panel,
// black for a light one. dim lowers its opacity: the last request failed.
func Mono(size int, white, dim bool) []byte {
	img := Image(size, Template)
	var c uint8
	if white {
		c = 255
	}
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2] = c, c, c
		if dim {
			img.Pix[i+3] = uint8(uint16(img.Pix[i+3]) * 2 / 5)
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

// Symbolic is the glyph as a symbolic SVG icon, which a Linux tray host recolors to its panel, with the icon name
// it goes by (the -symbolic suffix tells GNOME to recolor it). dim lowers its opacity: the last request failed.
func Symbolic(dim bool) (name string, svg []byte) {
	file, name := "svg/symbolic.svg", "seqnum-tray-symbolic"
	if dim {
		file, name = "svg/symbolic-error.svg", "seqnum-tray-error-symbolic"
	}
	svg, err := files.ReadFile(file)
	if err != nil {
		panic(err)
	}
	return name, svg
}
