package eyes

import (
	"math"

	"lookawaygo/internal/paint"
)

type eye struct {
	paint.Canvas
	o, x, y, dir float64
	bake         *Pair
}

const (
	ink   = 0x14243c
	white = 0xffffff
)

var (
	m    = paint.M
	oval = paint.Oval
	box  = paint.Box
)

// The two curves meet at the same curved lash line when o reaches zero.
// Shape controls how pointed the corners are. Tilt raises the outer corner.
func lid(w, h, o, shape, tilt float64) paint.Path {
	t := (1 - o) * 12
	a := shape * w
	return m(-w, -tilt).C(-a, t-h*o*1.33-tilt, a, t-h*o*1.33, w, 0).
		C(a, t+h*o*1.33, -a, t+h*o*1.33-tilt, -w, -tilt)
}

func (e eye) lens(w, h, shape, tilt float64, outline, tint int, iris func(paint.Canvas)) {
	if e.bake != nil {
		e.bakeLens(w, h, shape, tilt, outline, tint, iris)
		return
	}
	if e.o < .06 {
		switch outline {
		case 0x265232:
			outline = 0xdbff9b
		case 0x57322d:
			outline = 0xffd4a5
		case 0x152035, 0x211c56:
			outline = 0xf6fcff
		}
		e.Fill(m(-w-2, -tilt-2).C(-w*.48, 9-tilt, w*.42, 8, w+2, -2).C(w*.57, 16, -w*.46, 20-tilt, -w-2, -tilt-2), outline)
		return
	}
	e.Fill(lid(w+4, h+3/e.o, e.o, shape, tilt), outline)
	e.Clip(lid(w, h, e.o, shape, tilt), func(c paint.Canvas) {
		c.Gradient(box(-w, -h-tilt-1, 2*w, 2*h+tilt+4, 0), tint, white)
		iris(c.Local(e.x, e.y, 1, 1))
	})
}

func (e eye) gloss(c paint.Canvas, x, y, r float64) {
	c.Dot(x-e.dir*r*.33, y-r*.4, r*.23, white)
	c.Dot(x+e.dir*r*.31, y+r*.29, r*.105, white)
}

func (e eye) jewel(c paint.Canvas, x, y, r float64, outline, top, bottom int) {
	c.Dot(x, y, r, outline)
	c.Gradient(oval(x, y, r*.89, r*.89), top, bottom)
	c.Dot(x, y-1, r*.55, outline)
	e.gloss(c, x, y, r)
}

func (e eye) draw(id string) {
	switch id {
	case "lagoon":
		e.Fill(m(-35, -31).Q(-19, -56, 5, -46).Q(-21, -48, -35, -31), 0x145760)
		e.lens(39, 40, 1, 0, ink, 0xd0ebff, func(c paint.Canvas) {
			e.jewel(c, 6, 2, 29, 0x082f4c, 0x006d88, 0x39ffcc)
			c.Dot(6-e.dir*16, 4, 2, white)
		})
		e.Line(-46, -17, -52, -22, 4, 0x129f91)
		e.Line(-47, -7, -55, -8, 4, 0x129f91)
	case "lynx":
		e.Fill(m(-53, -34).Q(-25, -19, -17, -24).L(-36, -7).Q(-48, -13, -53, -34), 0x392036)
		e.lens(40, 25, .45, 12, 0x392036, 0xfff2b8, func(c paint.Canvas) {
			c.Gradient(oval(1, -5, 30, 34), 0xfe771f, 0xffe867)
			for i := 0; i < 10; i++ {
				a := .35 + float64(i)*.26
				c.Line(1+25*math.Cos(a), -5+25*math.Sin(a), 1+19*math.Cos(a), -5+19*math.Sin(a), 1.8, 0xe48a2d)
			}
			c.Fill(m(2, -34).Q(17, -5, 2, 21).Q(-12, -4, 2, -34), 0x29152b)
			c.Dot(2-e.dir*8, -14, 5, white)
			c.Dot(2+e.dir*6, 4, 2.5, white)
		})
		e.Fill(m(-38, -30).Q(-10, -49, 24, -28).Q(-9, -40, -38, -30), 0x9e5234)
		e.Line(-45, 7, -55, 10, 3, 0xd4772b)
		e.Line(-40, 15, -47, 22, 3, 0xd4772b)
	case "pulse":
		h := 3 + e.o*19
		x := e.x + 4
		e.Rect(x-20, -h-4, 40, 2*h+8, 14, 0x11436c)
		e.Gradient(box(x-15, -h, 30, 2*h, 11), 0x9bffff, 0x0ce6ff)
		if h > 11 {
			e.Rect(x-9, -h+5, 18, 5, 3, white)
		}
		for i := 0; i < 3; i++ {
			e.Rect(-32+float64(i)*6, 29, 3, 3, 1, 0x41a9cc)
		}
	case "aster":
		e.Line(-35, 4-28*e.o, -42, -5-29*e.o, 5, 0x492658)
		e.Line(-26, 6-38*e.o, -29, -4-40*e.o, 5, 0x492658)
		e.lens(36, 38, 1, 0, 0x432051, 0xffefff, func(c paint.Canvas) {
			c.Gradient(oval(3, 0, 31, 35), 0x39156c, 0xe169ef)
			c.Dot(3, -3, 20, 0x311652)
			c.Star(2, 0, 18, 0xfff5ae)
			c.Dot(3-e.dir*16, -16, 6, white)
			c.Star(3+e.dir*16, 16, 7, white)
		})
		e.Star(-50, -6, 9, 0xa048bf)
		e.Star(30, -38, 6, 0xf387bc)
	case "panda":
		e.Gradient(m(-38, -9).C(-20, -44, 24, -44, 34, -15).C(42, 10, 18, 37, -9, 41).C(-42, 46, -55, 19, -38, -9), 0x364568, 0x141f34)
		e.Fill(m(-32, -32).Q(-17, -51, 1, -43).Q(-17, -43, -32, -32), ink)
		e.lens(23, 23, .98, 0, 0x152035, 0xf1f4ff, func(c paint.Canvas) {
			c.Dot(4, 1, 18, 0x0d192e)
			e.gloss(c, 4, 1, 19)
		})
		e.Fill(oval(-43, 33, 11, 5), 0xff92a5)
	case "riviera":
		e.Fill(m(-55, -29).Q(-24, -37, 35, -18).Q(47, -11, 38, 12).C(33, 40, -25, 43, -38, 9).L(-55, -29), 0x87263b)
		e.Gradient(m(-56, -33).Q(-24, -41, 35, -22).Q(47, -15, 38, 8).C(33, 36, -25, 39, -38, 5).L(-56, -33), 0xff7972, 0xe62b54)
		e.Dot(-42, -23, 3, white)
		e = e.shift(0, 1)
		e.lens(30, 21, .89, 4, 0x701b3d, 0xffe8df, func(c paint.Canvas) {
			e.jewel(c, 2, -1, 20, 0x18255b, 0x2951be, 0x67d0ff)
		})
		e.Fill(m(-28, -42).Q(-6, -54, 20, -36).Q(-8, -48, -28, -42), 0x8b2849)
	case "owl":
		e.Gradient(oval(1, 2, 46, 44), 0x244562, 0x51769a)
		e.Dot(1, 3, 37, 0xffefcc)
		e = e.shift(1, 4)
		e.lens(30, 30, 1, 0, 0x152d4a, 0xffe39a, func(c paint.Canvas) {
			c.Gradient(oval(0, 0, 31, 31), 0xff8a20, 0xffed56)
			c.Dot(1, 0, 20, 0x142942)
			e.gloss(c, 1, 0, 25)
		})
		e.Fill(m(-53, -54).Q(-40, -39, -14, -40).Q(18, -43, 35, -17).Q(6, -36, -24, -25).Q(-44, -24, -53, -54), 0x244562)
		e.Fill(m(-42, -42).Q(-30, -35, -14, -35).Q(-33, -29, -42, -42), 0x77a9bd)
	case "pixel":
		h := math.Round(e.o*4) * 8
		e.Rect(-36, -h, 72, 2*h+8, 0, 0x1e2450)
		e.Rect(-28, -h-8, 56, 2*h+24, 0, 0x1e2450)
		if h < 8 {
			e.Rect(-28, 0, 56, 8, 0, 0x67f9df)
			return
		}
		e.Rect(-28, -h+8, 56, 2*h-8, 0, white)
		e.Rect(-20, -h, 40, 2*h+8, 0, white)
		x := math.Round(e.x/4) * 4
		e.Rect(x-12, -h, 32, 2*h+8, 0, 0x3a56c9)
		e.Rect(x-12, h-8, 32, 16, 0, 0x17c7cf)
		e.Rect(x-4, -h, 16, 2*h-8, 0, 0x161648)
		e.Rect(x-4, -h+8, 8, 8, 0, white)
		e.Rect(-56, -20, 16, 6, 0, 0x3a56c9)
		e.Rect(-51, -25, 6, 16, 0, 0x3a56c9)
	case "matcha":
		e.Gradient(oval(1, 0, 44, 44), 0xb4dd52, 0x458a39)
		e.Dot(1, 0, 39, 0x265232)
		e.lens(35, 35, 1, 0, 0x265232, 0xf3ffbb, func(c paint.Canvas) {
			c.Gradient(oval(0, 0, 35, 35), 0xd0eb74, 0xfcffa4)
			c.Rect(-24, -8, 48, 20, 10, 0x153d36)
			c.Dot(-11*e.dir, -3, 4, white)
		})
		e.Fill(oval(-38, 30, 10, 5), 0xb3dc51)
		e.Dot(-47, 19, 3.6, 0x539144)
		e.Dot(-52, 28, 2.7, 0x539144)
	case "ink":
		e.Fill(m(-31, -32).Q(-9, -52, 12, -40).Q(-12, -44, -31, -27), 0x431c42)
		if e.o < .2 {
			e.Fill(m(-28, 8).Q(0, -21, 24, 6).Q(3, -8, -28, 13), 0x421539)
		} else {
			e.Gradient(oval(5+e.x, e.y, 14, 29*e.o), 0x351132, 0x6a2452)
			e.Dot(5+e.x-4*e.dir, e.y-13*e.o, 4*e.o, white)
		}
		for i := 0; i < 3; i++ {
			x := -40 + float64(i)*9
			e.Line(x, 17, x-5, 27, 4, 0xf36b96)
		}
		e.Star(28, -26, 7, 0xf15c78)
	case "mocha":
		e.Fill(m(-33, -27).C(-8, -52, 28, -40, 32, -5).C(37, 27, 27, 41, -4, 38).Q(-57, 33, -33, -27), 0x57322d)
		e = e.shift(-2, 1)
		e.lens(32, 34, 1, 0, 0x57322d, 0xfff0d9, func(c paint.Canvas) {
			c.Gradient(oval(3, -3, 31, 36), 0x2f1723, 0xeb9340)
			c.Dot(3, -6, 25, 0x301825)
			c.Fill(oval(3-11*e.dir, -14, 8, 10), white)
			c.Dot(3+12*e.dir, -4, 4, 0xffebce)
			c.Dot(3+4*e.dir, 24, 3, 0xffce70)
		})
		e.Fill(m(-28, -39).Q(-8, -55, 11, -49).Q(17, -45, 10, -42).Q(-10, -46, -28, -39), 0xa15e34)
		e.Dot(-43, 16, 3, 0xc37e55)
		e.Dot(-49, 23, 2, 0xc37e55)
		e.Dot(-38, 25, 2, 0xc37e55)
	case "cosmos":
		e.Dot(1, 0, 39, 0x44357c)
		e.Gradient(oval(1, 0, 36, 36), 0x172552, 0x8471ff)
		e.lens(31, 31, 1, 0, 0x211c56, 0x4844a6, func(c paint.Canvas) {
			c.Gradient(oval(0, 0, 32, 32), 0x171946, 0x6265d9)
			c.Dot(1, 0, 22, 0x7ddbf8)
			c.Dot(-3, -3, 20, 0x1c1b58)
			c.Star(-7, -8, 10, white)
			c.Dot(12, -18, 2, white)
			c.Dot(-15, 8, 2, 0xffbfdf)
		})
		e.Fill(m(-37, -10).C(-86, -8, -24, 45, 32, 31).Q(49, 26, 36, 14).C(46, 38, -73, 1, -37, -10), 0xf481ad)
		e.Star(-43, -29, 8, 0x7353cf)
		e.Dot(31, -31, 4, 0xf7789e)
	}
}
func (e eye) shift(x, y float64) eye { e.Canvas = e.Local(x, y, 1, 1); return e }

func visor(c paint.Canvas) {
	c.Rect(-104, -29, 208, 58, 16, 0x536894)
	c.Gradient(box(-96, -42, 192, 84, 36), 0x465b89, 0x192548)
	c.Rect(-90, -36, 180, 70, 31, 0x0d1936)
	c.Fill(m(-66, -31).L(35, -31).L(21, -24).L(-73, -24), 0x213458)
	c.Dot(0, 26, 3, 0x32deed)
}
