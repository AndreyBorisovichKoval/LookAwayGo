package eyes

import (
	"image"
	"lookawaygo/internal/paint"
	"math"
)

// Split the original illustrations at the aperture. A moving lid exposes
// parts of the original, independently translated left and right irises.
func (v *Pair) classicParts(c paint.Canvas) {
	switch v.id {
	case "pulse":
		visor(c)
		return
	case "ink", "pixel":
		return
	case "riviera":
		c.Fill(paint.M(-18, -9).Q(0, -20, 18, -9).L(17, 0).Q(0, -11, -17, 0), 0x8b2242)
		c.Fill(paint.M(-18, -12).Q(0, -23, 18, -12).L(17, -4).Q(0, -15, -17, -4), 0xfa5160)
	case "owl":
		c.Gradient(paint.M(-9, 11).Q(0, 5, 9, 11).Q(7, 18, 0, 23).Q(-7, 18, -9, 11), 0xffbc42, 0xec782a)
	}
	for _, dir := range []float64{1, -1} {
		e := eye{Canvas: c.Local(-49*dir, 0, 1, dir), o: 1, dir: dir, bake: v}
		e.draw(v.id)
	}
}

func (e eye) bakeLens(w, h, shape, tilt float64, outline, tint int, iris func(paint.Canvas)) {
	v := e.bake
	v.mat.width, v.mat.height, v.mat.tilt = w, h, tilt
	v.mat.point, v.mat.edge = math.Max(0, 1-shape), outline
	size := int(math.Ceil((max(w, h)+tilt+7)*v.scale)) * 2
	c := paint.New(size, size, 1)
	c.Gradient(box(0, 0, float64(size), float64(size), 0), tint, white)
	iris(c.Local(float64(size)/2, float64(size)/2, v.scale, e.dir))
	if e.dir == 1 {
		v.lens = c.RGBA
	} else {
		v.second = c.RGBA
	}
}

// Three graphic symbols have no iris and instead animate their full shape.
func (v *Pair) drawSymbol(p Pose) *image.RGBA {
	mid := float64(v.dst.Rect.Dx()) / 2
	c := paint.CanvasFor(v.dst, 1).Local(mid, mid/2, v.scale, 1)
	for _, dir := range []float64{1, -1} {
		e := eye{Canvas: c.Local(-49*dir, 0, 1, dir), o: p.Open, dir: dir, x: p.LookX * dir, y: p.LookY}
		e.draw(v.id)
	}
	return v.dst
}
