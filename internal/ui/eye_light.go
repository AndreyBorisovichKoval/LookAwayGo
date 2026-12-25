package ui

import (
	"image"
	"lookawaygo/internal/core"
)

// Percentages refer to opacity, so a higher value stands out more.
func EyeOpacity(s core.Settings, b Backdrop) int {
	if !s.AutoOpacity {
		return s.Alpha
	}
	if s.SoftAuto && s.EyeMode == core.Delicate {
		switch b {
		case Dark:
			return 30
		case Light:
			return 32
		default:
			return 40
		}
	}
	switch b {
	case Dark:
		return [...]int{62, 74, 86}[s.EyeMode]
	case Light:
		return [...]int{70, 82, 94}[s.EyeMode]
	default:
		return [...]int{80, 90, 100}[s.EyeMode]
	}
}

// Map each color channel in premultiplied space, keeping the original alpha.
// A smooth shoulder rolls bright whites off without blurring the iris, changing
// silhouette coverage or brightening the transparent edges around the lids.
type ToneTable [256][256]byte

func makeTone(peak int) *ToneTable {
	var table ToneTable
	// Keep dark tones intact. The quadratic knee is tangent to the
	// original ramp and stays monotonic through the last sample.
	knee := float64(255 - 2*(255-peak) - 16)
	for alpha := 1; alpha < 256; alpha++ {
		for c := 0; c <= alpha; c++ {
			x := float64(c) * 255 / float64(alpha)
			t := max(0., x-knee) / (255 - knee)
			y := x - float64(255-peak)*t*t
			table[alpha][c] = byte(y*float64(alpha)/255 + .5)
		}
	}
	return &table
}

var tones = [2][3]*ToneTable{
	{makeTone(211), makeTone(231), makeTone(246)},
	{makeTone(184), makeTone(206), makeTone(222)},
}

func EyeTone(s core.Settings, night bool) *ToneTable {
	if night {
		return tones[1][s.EyeMode]
	}
	return tones[0][s.EyeMode]
}

// Apply is used for the in-panel samples and gallery. The Windows host
// folds these lookups into the RGBA to BGRA conversion for full-size frames.
func (t *ToneTable) Apply(im *image.RGBA) {
	for y := 0; y < im.Rect.Dy(); y++ {
		row := im.Pix[y*im.Stride:][:im.Rect.Dx()*4]
		for i := 0; i < len(row); i += 4 {
			p := row[i : i+4]
			lut := &t[p[3]]
			p[0], p[1], p[2] = lut[p[0]], lut[p[1]], lut[p[2]]
		}
	}
}
