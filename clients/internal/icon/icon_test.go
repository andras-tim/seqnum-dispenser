package icon

import (
	"bytes"
	"encoding/binary"
	"image/png"
	"testing"
)

func TestPNGDecodes(t *testing.T) {
	for _, style := range []Style{Template, Color, Error} {
		img, err := png.Decode(bytes.NewReader(PNG(32, style)))
		if err != nil {
			t.Fatal(err)
		}
		if b := img.Bounds(); b.Dx() != 32 || b.Dy() != 32 {
			t.Errorf("size %v", b)
		}
	}
}

func TestGlyphHasInkAndTransparency(t *testing.T) {
	img := Image(32, Template)
	opaque, clear := 0, 0
	for i := 3; i < len(img.Pix); i += 4 {
		switch img.Pix[i] {
		case 0:
			clear++
		case 255:
			opaque++
		}
	}
	if opaque < 50 || clear < 300 {
		t.Errorf("opaque %d, clear %d", opaque, clear)
	}
}

func TestICOHeaderAndEntries(t *testing.T) {
	sizes := []int{16, 32, 48}
	data := ICO(Color, sizes...)
	var header [3]uint16
	if err := binary.Read(bytes.NewReader(data[:6]), binary.LittleEndian, &header); err != nil {
		t.Fatal(err)
	}
	if header != [3]uint16{0, 1, 3} {
		t.Fatalf("header %v", header)
	}
	for i, s := range sizes {
		entry := data[6+16*i : 6+16*(i+1)]
		want := byte(s)
		if entry[0] != want || entry[1] != want {
			t.Errorf("entry %d dims %d x %d", i, entry[0], entry[1])
		}
		size := binary.LittleEndian.Uint32(entry[8:12])
		offset := binary.LittleEndian.Uint32(entry[12:16])
		if _, err := png.Decode(bytes.NewReader(data[offset : offset+size])); err != nil {
			t.Errorf("entry %d: %v", i, err)
		}
	}
}

func TestEveryStyleAndSize(t *testing.T) {
	for style := range names {
		for _, size := range Sizes {
			img := Image(size, style)
			if b := img.Bounds(); b.Dx() != size || b.Dy() != size {
				t.Errorf("%s-%d: size %v", names[style], size, b)
			}
		}
	}
}
