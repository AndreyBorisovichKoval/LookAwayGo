package ui

import (
	"image"
	"lookawaygo/internal/core"
	"testing"
)

func TestLargeOverlay(t *testing.T) {
	for _, work := range []image.Rectangle{image.Rect(0, 0, 2560, 1380), image.Rect(-3840, 80, 0, 2160), image.Rect(0, -1770, 1080, 90), image.Rect(0, 0, 1280, 680), image.Rect(0, 0, 800, 520)} {
		for _, dpi := range []int{96, 120, 168, 192} {
			screen := Screen{Work: work, DPI: dpi}
			for _, pc := range []int{0, 15, 75, 90} {
				for position := range 12 {
					r := screen.EyeArea(3840, pc, true, position, 50, 55, work.Min)
					gap := int(screen.Scale()*80) + 9
					if r.Empty() || !r.In(work) || r.Dx() != r.Dy()*2 || r.Min.Y-work.Min.Y < gap && work.Max.Y-r.Max.Y < gap {
						t.Fatal(dpi, work, pc, position, r)
					}
					if work.Dx() == 2560 && pc == 75 && r.Dx() != 1920 {
						t.Fatal(r)
					}
				}
			}
		}
	}
}
func TestSliderBounds(t *testing.T) {
	s := core.Defaults()
	for k := core.Blink; k <= core.Walk; k++ {
		p := Panel{Page: "timers", Section: 1, Selected: k}
		f, ok := p.Number(&s, "interval")
		if !ok {
			t.Fatal(k)
		}
		r := image.Rect(10, 5, 320, 51)
		if f.Slide(r, -10) != f.Low || f.Slide(r, 999) != f.High {
			t.Fatal(k)
		}
	}
}
