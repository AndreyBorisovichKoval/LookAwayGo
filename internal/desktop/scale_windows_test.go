package desktop

import (
	"image"
	"image/color"
	"testing"
)

func TestAlphaScale(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 2, 2))
	im.SetRGBA(0, 0, color.RGBA{5, 20, 80, 130})
	im.SetRGBA(1, 1, color.RGBA{255, 0, 0, 255})
	d := dib{pix: make([]byte, 36), w: 3, h: 3}
	d.scale(im)
	for _, v := range []struct {
		i    int
		want [4]byte
	}{{0, [4]byte{80, 20, 5, 130}}, {4, [4]byte{20, 5, 66, 97}}, {8, [4]byte{0, 0, 255, 255}}} {
		if got := [4]byte(d.pix[4*v.i:]); got != v.want {
			t.Errorf("%d: got %v want %v", v.i, got, v.want)
		}
	}
}
