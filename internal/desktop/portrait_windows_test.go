package desktop

import (
	stdbytes "bytes"
	"math"
	"testing"

	"lookawaygo/internal/core"
	"lookawaygo/internal/eyes"
	"lookawaygo/internal/paint"
	"lookawaygo/internal/ui"
)

func TestReconstructionWeights(t *testing.T) {
	const alpha = 255 << 48
	for n := 0; n < 160; n++ {
		k := sampleAt(n, 5, 160)
		f := float64(k.w) / 256
		s := .5 * f * (1 - f)
		c := f * (.5 + f*(2-1.5*f))
		for _, p := range [][4]uint64{{0, 0, 255, 255}, {255, 30, 171, 16}, {20, 22, 40, 50}, {21, 249, 249, 21}, {255, 0, 0, 255}} {
			a, b, x, d := p[0]|alpha, p[1]|alpha, p[2]|alpha, p[3]|alpha
			v := k.cubic(a, b, x, d)
			expected := max(0., min(255., -s*(1-f)*float64(p[0])+(1+s-c)*float64(p[1])+c*float64(p[2])-s*f*float64(p[3])))
			if math.Abs(float64(byte(v))-expected) > 2 || v>>48 != 255 {
				t.Fatal(k, p, v, expected)
			}
			if k.cubic(a, 0, x, d) != paint.Lerp(0, x, k.w) {
				t.Fatal("halo ringing", k)
			}
		}
	}
}

func TestCubicPackedChannels(t *testing.T) {
	for n := 0; n < 2048; n++ {
		k := sampleAt(n, 733, 2048)
		var p [4]uint64
		for i := range p {
			p[i] = 255 << 48
			for j := range 3 {
				p[i] |= uint64(byte((n+97*i+13*j)*(i+17*j+3))) << (16 * j)
			}
		}
		got := k.cubic(p[0], p[1], p[2], p[3])
		mid, outer := paint.Lerp(p[1], p[2], k.inner), paint.Lerp(p[0], p[3], k.w)
		for shift := 0; shift < 64; shift += 16 {
			x, y := int(byte(mid>>shift)), int(byte(outer>>shift))
			want := max(0, min(255, x+(((x-y)*int(k.extra)+128)>>8)))
			if int(uint16(got>>shift)) != want {
				t.Fatal(n, shift, want, got)
			}
		}
	}
}

func TestScaledPortraitMatchesFreshFrame(t *testing.T) {
	for i, w := range []int{1280, 1920, 2560, 3840} {
		id := []string{"aurora", "atlas"}[i%2]
		var rr ui.Renderer
		newBuffer := func() *dib { return &dib{w: w, h: w / 2, pix: make([]byte, w*w*2)} }
		cached, fresh := newBuffer(), newBuffer()
		for j, o := range []float64{1, 1, .47, 0, 0, 1, 1} {
			p := eyes.Pose{Open: o, LookX: float64(j) - 3, LookY: 1}
			im := rr.Eyes(id, w, p, ui.Dark, eyes.Sculpted, eyes.High, true)
			tone := ui.EyeTone(core.Defaults(), j == 6)
			cached.scalePortrait(im, tone, p, true)
			fresh.resize.source = nil
			if j == 4 {
				// Compare both levels of caching against a new closed frame.
				im = new(ui.Renderer).Eyes(id, w, p, ui.Dark, eyes.Sculpted, eyes.High, true)
			}
			fresh.scalePortrait(im, tone, p, true)
			if !stdbytes.Equal(cached.pix, fresh.pix) {
				t.Fatal("stale portrait rows", id, w, p)
			}
		}
	}
}
