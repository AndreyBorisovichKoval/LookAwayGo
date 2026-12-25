package ui

import (
	"image"
	"testing"

	"lookawaygo/internal/core"
	"lookawaygo/internal/eyes"
)

func TestAdaptation(t *testing.T) {
	for _, s := range []Screen{
		{Work: image.Rect(0, 0, 800, 560), DPI: 96},
		{Work: image.Rect(-1920, 20, 0, 1060), DPI: 120},
		{Work: image.Rect(0, -1600, 900, 0), DPI: 144},
		{Work: image.Rect(2300, 0, 6140, 2090), DPI: 192},
		{Work: image.Rect(10, 10, 1376, 760), DPI: 168},
	} {
		window, portrait := s.Window()
		if portrait != (s.Work.Dy() > s.Work.Dx()) {
			t.Fatal(s)
		}
		for _, r := range []image.Rectangle{window, s.Card(), s.Eyes(480), s.Eyes(120)} {
			if !r.In(s.Work) || r.Empty() {
				t.Fatal(s, r)
			}
			if d := r.Min.Add(r.Max).Sub(s.Work.Min.Add(s.Work.Max)); d.X < -1 || d.Y < -1 || d.X > 1 || d.Y > 1 {
				t.Fatal(d)
			}
		}
	}
}
func TestBackground(t *testing.T) {
	for _, v := range []struct {
		samples []int
		want    Backdrop
	}{
		{nil, Busy}, {[]int{245, 250, 244}, Light}, {[]int{15, 19, 20}, Dark}, {[]int{5, 255, 10}, Busy}, {[]int{140, 80, 140, 80}, Busy},
	} {
		for _, dark := range []bool{false, true} {
			if Detect(v.samples, dark) != v.want {
				t.Fatal(v)
			}
		}
	}
}
func TestAllHits(t *testing.T) {
	fonts := NewType()
	for _, portrait := range []bool{false, true} {
		for _, timers := range []bool{false, true} {
			w, h := Dimensions(portrait)
			im, hits := PanelImage(fonts, Panel{Config: core.Defaults(), Timers: timers, Portrait: portrait}, w, h)
			for _, hit := range hits {
				if !hit.Rect.In(im.Bounds()) || HitTest(hits, hit.Rect.Min.Add(hit.Rect.Max).Div(2)) != hit.Action {
					t.Fatal(hit)
				}
			}
		}
	}
}

func TestTransparentEdges(t *testing.T) {
	for _, id := range eyes.IDs() {
		for _, mode := range []Backdrop{Light, Dark, Busy} {
			im := BlinkImage(id, 240, eyes.Pose{Open: 1}, mode)
			if im.RGBAAt(0, 0).A != 0 {
				t.Fatal("opaque corner", id)
			}
			for i := 0; i < len(im.Pix); i += 4 {
				if max(im.Pix[i], im.Pix[i+1], im.Pix[i+2]) > im.Pix[i+3] {
					t.Fatal("not premultiplied", id)
				}
			}
		}
	}
}
