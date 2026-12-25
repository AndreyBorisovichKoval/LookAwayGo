package ui

import (
	"image"
	"math"
)

type Screen struct {
	Bounds, Work image.Rectangle
	DPI          int
	Number       int // Windows DISPLAY number, independent of enumeration order
}

func (s Screen) Scale() float64 { return float64(max(96, s.DPI)) / 96 }
func Center(r image.Rectangle, w, h int) image.Rectangle {
	w, h = min(r.Dx(), w), min(r.Dy(), h)
	p := r.Min.Add(image.Pt((r.Dx()-w)/2, (r.Dy()-h)/2))
	return image.Rectangle{Min: p, Max: p.Add(image.Pt(w, h))}
}
func (s Screen) Eyes(width int) image.Rectangle {
	w := min(int(math.Round(float64(width)*s.Scale())), s.Work.Dx()*4/5, s.Work.Dy()*7/5)
	return Center(s.Work, w, w/2)
}

// Percent and fixed modes use physical display pixels. Leave enough room
// for a separate DPI-scaled snooze bar, including near the cursor.
func (s Screen) EyeArea(px, percent int, caption bool, pos, x, y int, cursor image.Point) image.Rectangle {
	w := px
	if percent > 0 {
		w = s.Work.Dx() * percent / 100
	}
	bar := 44
	if caption {
		bar = 80
	}
	gap := int(float64(bar)*s.Scale()) + 9
	h := max(1, s.Work.Dy()-gap)
	w = max(2, min(w, s.Work.Dx(), 2*h)) &^ 1
	area := s.Place(Center(s.Work, w, w/2), pos, x, y, cursor)
	if area.Max.Y+gap > s.Work.Max.Y && area.Min.Y-gap < s.Work.Min.Y {
		if area.Min.Y-s.Work.Min.Y < s.Work.Max.Y-area.Max.Y {
			area = area.Add(image.Pt(0, s.Work.Max.Y-gap-area.Max.Y))
		} else {
			area = area.Add(image.Pt(0, s.Work.Min.Y+gap-area.Min.Y))
		}
	}
	return area
}
func (s Screen) Card() image.Rectangle {
	return s.NoticeArea(316)
}
func (s Screen) NoticeArea(height int) image.Rectangle {
	scale := min(s.Scale(), float64(s.Work.Dx())/540, float64(s.Work.Dy())/float64(height+34))
	w := int(500 * scale)
	return Center(s.Work, w, int(float64(height)*(float64(w)/500)))
}

const (
	Wide   = 920
	Narrow = 690
)

func Dimensions(portrait bool) (int, int) {
	if portrait {
		return Narrow, 914
	}
	return Wide, 768
}
func (s Screen) Window() (image.Rectangle, bool) {
	portrait := s.Work.Dx() < s.Work.Dy()
	w, h := Dimensions(portrait)
	scale := min(s.Scale(), float64(s.Work.Dx())*.96/float64(w), float64(s.Work.Dy())*.91/float64(h))
	return Center(s.Work, int(float64(w)*scale), int(float64(h)*scale)), portrait
}

type Backdrop int

const (
	Light Backdrop = iota
	Dark
	Busy
)

// Sampled luminance, no image retention. Wide contrast or frequent transitions
// usually mean text, a patterned wallpaper or a video.
func Detect(samples []int, systemDark bool) Backdrop {
	if len(samples) == 0 {
		return Busy
	}
	sum, lo, hi, delta := 0, 255, 0, 0
	for i, n := range samples {
		sum += n
		lo, hi = min(lo, n), max(hi, n)
		if i > 0 {
			delta += int(math.Abs(float64(n - samples[i-1])))
		}
	}
	if hi-lo > 70 || delta/len(samples) > 25 {
		return Busy
	}
	avg := sum / len(samples)
	if avg < 116 || (avg < 140 && systemDark) {
		return Dark
	}
	return Light
}
