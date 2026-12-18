// Package icon serves the tray and notification icons: PNG files rendered from the logo masters
// (assets/logo/*.svg) by make icons.
//
// The glyph is a "#" (a number sign) on a transparent background: black for the macOS template icon (the menu
// bar recolors it for light and dark), white with a dark outline for the Windows tray.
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

//go:embed png/*.png
var files embed.FS

// Style selects the master the icon comes from.
type Style int

const (
	Template Style = iota // black, macOS template image
	Light                 // white glyph with a dark outline, for a dark or light Windows taskbar
	Error                 // like Light, with a red mark: the last request failed
)

// Sizes are the pixel sizes rendered for every style.
var Sizes = []int{16, 20, 24, 32, 48, 64}

var names = map[Style]string{Template: "template", Light: "light", Error: "error"}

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
