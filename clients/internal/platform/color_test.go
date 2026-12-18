package platform

import "testing"

func TestDarkColor(t *testing.T) {
	for _, c := range []struct {
		name    string
		r, g, b uint8
		dark    bool
	}{
		{"black", 0, 0, 0, true},
		{"white", 255, 255, 255, false},
		{"default blue accent", 0x00, 0x5a, 0x9e, true},
		{"yellow accent", 0xff, 0xb9, 0x00, false},
		{"dark gray", 0x66, 0x66, 0x66, true},
		{"mid gray: black has the edge", 0x77, 0x77, 0x77, false},
		{"light gray", 0xcc, 0xcc, 0xcc, false},
	} {
		if got := darkColor(c.r, c.g, c.b); got != c.dark {
			t.Errorf("%s: dark %v, want %v", c.name, got, c.dark)
		}
	}
}
