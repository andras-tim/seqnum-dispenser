package platform

import "math"

// darkColor reports whether a panel of this color needs a white icon: black has more contrast on it than white
// (WCAG relative luminance below 0.179).
func darkColor(r, g, b uint8) bool {
	lin := func(c uint8) float64 {
		v := float64(c) / 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r)+0.7152*lin(g)+0.0722*lin(b) < 0.179
}
