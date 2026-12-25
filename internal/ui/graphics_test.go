package ui

import (
	"bytes"
	"image"
	"lookawaygo/internal/core"
	"lookawaygo/internal/eyes"
	"reflect"
	"testing"
)

func TestAllOverlayModes(t *testing.T) {
	var r Renderer
	for _, style := range []int{eyes.Sculpted, eyes.Minimal, eyes.Classic} {
		for _, id := range eyes.IDs()[:12] {
			for _, bg := range []Backdrop{Dark, Light, Busy} {
				old := r.Eyes(id, 242, eyes.Pose{Open: 1}, bg, style, eyes.Adaptive, bg != Light)
				original := bytes.Clone(old.Pix)
				for _, amount := range []float64{0, .045, .55, 1} {
					im := r.Eyes(id, 242, eyes.Pose{Open: amount}, bg, style, eyes.Adaptive, bg != Light)
					if im.Bounds() != image.Rect(0, 0, 242, 121) || im.Pix[3] != 0 || bytes.Equal(im.Pix, original) != (amount == 1) {
						t.Fatal(id, bg, amount, style)
					}
					for i := 0; i < len(im.Pix); i += 4 {
						if max(im.Pix[i], im.Pix[i+1], im.Pix[i+2]) > im.Pix[i+3] {
							t.Fatalf("alpha %s %d %d %d", id, bg, style, i)
						}
					}
				}
			}
		}
	}
}
func TestNativeResolutionAndSmoothing(t *testing.T) {
	var r Renderer
	for _, w := range []int{1280, 1920, 2560, 3840} {
		im := r.Eyes("lagoon", w, eyes.Pose{Open: 1}, Light, eyes.Sculpted, eyes.Adaptive, false)
		if im.Rect.Dx() != w || im.Rect.Dy() != w/2 {
			t.Fatal(im.Rect)
		}
		// A continuous, symmetric outline, including the nearly vertical edges.
		for x := int(.124 * float64(w)); x < int(.472*float64(w)); x++ {
			if im.RGBAAt(x, w/4).A < 254 {
				t.Fatalf("hole at x=%d/%d", x, w)
			}
		}
	}
	hi := r.Eyes("owl", 640, eyes.Pose{Open: 1}, Light, eyes.Sculpted, eyes.High, false)
	ultra := r.Eyes("owl", 640, eyes.Pose{Open: 1}, Light, eyes.Sculpted, eyes.Ultra, false)
	if bytes.Equal(hi.Pix, ultra.Pix) {
		t.Fatal("ultra material not applied")
	}
}
func TestSceneCache(t *testing.T) {
	s, tpe := core.Defaults(), NewType()
	var r CardRenderer
	for _, kind := range []core.Kind{core.Far, core.Walk} {
		for _, style := range []int{eyes.Sculpted, eyes.Classic, eyes.Minimal} {
			s.Graphics = style
			n := Notice{Kind: kind, Seconds: 17, Total: 20, Title: s.Label(kind), Text: s.Prompts(kind)[0], Demo: true}
			for i, sec := range []float64{0, .5, 6.4, 8.0} {
				n.Motion = sec
				if i == 2 {
					s.Quality = eyes.Ultra
				}
				if i == 3 {
					s.Quality = eyes.Adaptive
				}
				im, hits := r.Frame(tpe, n, s, 625)
				fresh, buttons := NoticeImage(tpe, n, s, 625)
				if !bytes.Equal(im.Pix, fresh.Pix) || !reflect.DeepEqual(hits, buttons) {
					for j, v := range im.Pix {
						if v != fresh.Pix[j] {
							t.Fatalf("cache differs at (%d,%d) for %d %d %g", j%im.Stride/4, j/im.Stride, kind, style, sec)
						}
					}
					t.Fatal("hit targets differ")
				}
			}
		}
	}
}
func BenchmarkWindowsFrames(b *testing.B) {
	for _, style := range []int{eyes.Sculpted, eyes.Classic, eyes.Minimal} {
		b.Run([]string{"sculpted", "classic", "minimal"}[style], func(b *testing.B) {
			var r Renderer
			r.Eyes("lagoon", 1920, eyes.Pose{Open: 1}, Light, style, eyes.Adaptive, false)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				r.Eyes("lagoon", 1920, eyes.Pose{Open: .72}, Light, style, eyes.Adaptive, false)
			}
		})
	}
}
