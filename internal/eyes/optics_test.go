package eyes

import (
	"bytes"
	"math"
	"testing"
)

func TestIrisSeamAndSubpixelGaze(t *testing.T) {
	for n := 16; n <= 1024; n *= 2 {
		for _, a := range []float64{-.5, -.003, .076, .498} {
			if math.Abs(strands(a, n)-strands(a+1, n)) > 1e-10 {
				t.Fatal("polar seam", n, a)
			}
		}
	}
	v := NewPair("lagoon", 480, Sculpted, High, false, nil)
	open := bytes.Clone(v.Frame(Pose{Open: 1}).Pix)
	// 0.1 output pixel must already produce a response, even before
	// the center moves to the next integral pixel.
	im := v.Frame(Pose{Open: 1, LookX: .05})
	if bytes.Equal(open, im.Pix) {
		t.Fatal("rounded gaze")
	}
	for i := 3; i < len(im.Pix); i += 4 {
		if im.Pix[i] != open[i] {
			t.Fatal("gaze changed silhouette", i)
		}
	}
}

func TestPartialFramesMatchFullRender(t *testing.T) {
	for _, id := range IDs() {
		if Human(id) {
			continue
		}
		for _, style := range []int{Sculpted, Minimal, Classic} {
			v := NewPair(id, 382, style, Adaptive, true, nil)
			for _, p := range []Pose{{1, 0, 0}, {1, -4.99, 2.79}, {1, 5, -3}, {1, 4.977, -2.96}, {.48, 2, 1}, {0, 2, 1}, {0, -1, 1}, {1, 0, 0}} {
				old := bytes.Clone(v.Frame(p).Pix)
				v.painted = false
				if !bytes.Equal(old, v.Frame(p).Pix) {
					t.Fatal(id, style, p, "stale pixels")
				}
				for i := 0; i < len(old); i += 4 {
					if max(old[i], old[i+1], old[i+2]) > old[i+3] {
						t.Fatal(id, style, p, "invalid transparency", i)
					}
				}
			}
		}
	}
}

func TestNativeSizeLids(t *testing.T) {
	for i, width := range []int{1920, 2560, 3840} {
		id := []string{"lagoon", "lynx", "cosmos"}[i]
		v := NewPair(id, width, Sculpted, High, i%2 == 0, nil)
		for _, p := range []Pose{{1, 1.275, -1}, {1, -2, 0}, {.52, 2, 1}, {.03, -2.5, 1}, {0, 0, 0}} {
			im := v.Frame(p)
			if im.Rect.Dx() != width || im.Rect.Dy() != width/2 || im.Pix[3] != 0 {
				t.Fatal(width, id, p)
			}
			if p.Open == 1 && p.LookX < 0 {
				prev := bytes.Clone(im.Pix)
				v.painted = false
				if !bytes.Equal(prev, v.Frame(p).Pix) {
					t.Fatalf("partial update at %d px", width)
				}
			}
		}
	}
}

func TestPortraitMotionBounds(t *testing.T) {
	for id, h := range humans {
		base := PortraitFrame(id, Pose{Open: 1})
		if len(base.Pix) != base.Stride*base.Rect.Dy() || cap(base.Pix) != len(base.Pix) || &base.Pix[0] != &h.atlas.Pix[0] {
			t.Fatal(id, "portrait storage")
		}
		for _, o := range []float64{1, .88, .5, .17, 0} {
			im := PortraitFrame(id, Pose{o, 5, -3})
			a, b := PortraitRows(o == 1)
			if !bytes.Equal(base.Pix[:a*base.Stride], im.Pix[:a*base.Stride]) || !bytes.Equal(base.Pix[b*base.Stride:], im.Pix[b*base.Stride:]) {
				t.Fatal(id, o, "out of bounds")
			}
		}
	}
}
