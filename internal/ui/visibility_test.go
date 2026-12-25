package ui

import (
	"image"
	"testing"

	"lookawaygo/internal/core"
	"lookawaygo/internal/eyes"
)

func TestOpacityAndHighlights(t *testing.T) {
	s := core.Defaults()
	for mode, values := range [][3]int{{30, 32, 40}, {74, 82, 90}, {86, 94, 100}} {
		s.EyeMode = mode
		for i, b := range []Backdrop{Dark, Light, Busy} {
			s.AutoOpacity = true
			if got := EyeOpacity(s, b); got != values[i] {
				t.Fatal(mode, b, got)
			}
			for _, n := range []int{25, 68, 100} {
				s.AutoOpacity = false
				s.Alpha = n
				if got := EyeOpacity(s, b); got != n {
					t.Fatal("manual override", got)
				}
			}
		}
		day, night := EyeTone(s, false), EyeTone(s, true)
		if night[255][255] >= day[255][255] || day[255][255] == 255 {
			t.Fatal("white point")
		}
		for a := 0; a < 256; a++ {
			for c := 0; c <= a; c++ {
				if night[a][c] > day[a][c] || int(day[a][c]) > c || c > 0 && (day[a][c] < day[a][c-1] || night[a][c] < night[a][c-1]) {
					t.Fatal("non-monotone tone", mode, a, c)
				}
			}
		}
	}
}
func TestDelicateArtwork(t *testing.T) {
	s := core.Defaults()
	var r Renderer
	for _, id := range append(eyes.IDs(), "") {
		for _, b := range []Backdrop{Dark, Light, Busy} {
			// Include portraits and the custom-media plate.
			src := r.Eyes(id, 320, eyes.Pose{Open: 1}, b, s.Graphics, s.Quality, b != Light)
			im := image.NewRGBA(src.Bounds())
			copy(im.Pix, src.Pix)
			EyeTone(s, false).Apply(im)
			seen := false
			for i := 0; i < len(im.Pix); i += 4 {
				p := im.Pix[i : i+4]
				bright := max(p[0], p[1], p[2])
				if p[3] != src.Pix[i+3] || bright > p[3] || bright > 211 {
					t.Fatal(id, b, i, p)
				}
				if bright > 60 {
					seen = true
				}
			}
			if !seen {
				t.Fatal("hidden eyes", id, b)
			}
		}
	}
}
func TestVisibilityControls(t *testing.T) {
	f := NewType()
	for lang := 0; lang < 3; lang++ {
		for _, dpi := range []int{96, 120, 192} {
			for _, narrow := range []bool{false, true} {
				p := Panel{Config: core.Defaults(), Page: "settings", Section: VisibilitySection, Portrait: narrow, Dark: narrow, Contrast: dpi == 192}
				p.Config.EN, p.Config.Tajik = lang == 1, lang == 2
				p.Config.AutoOpacity = !narrow
				w, h := Dimensions(p.Portrait)
				im, hits := PanelImage(f, p, w*dpi/96, h*dpi/96)
				found := map[string]bool{}
				for _, hit := range hits {
					if !hit.Rect.In(im.Bounds()) || HitTest(hits, hit.Rect.Min.Add(hit.Rect.Max).Div(2)) != hit.Action {
						t.Fatal(dpi, hit)
					}
					found[hit.Action] = true
				}
				for _, k := range []string{"eyemode:0", "eyemode:1", "eyemode:2", "opt:autoopacity", "slide:opacity", "inc:opacity", "dec:opacity", "opt:opacity", "opt:nighteyes", "opt:nighthours", "preview"} {
					if !found[k] {
						t.Fatal("absent", k)
					}
				}
			}
		}
	}
}
