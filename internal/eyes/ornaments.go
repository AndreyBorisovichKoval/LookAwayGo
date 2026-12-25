package eyes

import "lookawaygo/internal/paint"

// Painted once per overlay. The eyelids and optical surfaces are composited
// on top, leaving the frames, brows and small character accents at rest.
func (v *Pair) ornaments(c paint.Canvas) {
	if v.id == "pulse" {
		visor(c)
		c.Line(-65, -39, 50, -39, 1.7, 0x75b8ff)
		c.Rect(-6, 24, 12, 4, 2, 0x6bfdff)
	}
	if v.id == "riviera" {
		c.Gradient(m(-19, -9).Q(0, -22, 19, -9).L(16, 1).Q(0, -11, -16, 1), 0xff7280, 0xaa183c)
	}
	if v.id == "owl" {
		c.Gradient(m(-9, 11).Q(0, 4, 9, 11).L(0, 25), 0xffce42, 0xc2431d)
	}
	for _, dir := range []float64{1, -1} {
		e := c.Local(-49*dir, 0, 1, dir)
		col := v.mat.edge
		if v.dark {
			col = paint.Mix(v.mat.light, white, .5)
		}
		switch v.id {
		case "lagoon":
			e.Gradient(m(-36, -31).Q(-21, -57, 8, -47).Q(13, -44, 8, -42).Q(-18, -48, -36, -31), 0x21c5b4, col)
			e.Line(-46, -17, -52, -22, 4, 0x129f91)
			e.Line(-47, -7, -55, -8, 4, 0x129f91)
		case "lynx":
			e.Gradient(m(-54, -36).Q(-26, -18, -13, -26).L(-37, -3).Q(-52, -12, -54, -36), 0xa04233, 0x331435)
			e.Fill(m(-41, -36).Q(-13, -57, 22, -32).Q(-10, -44, -41, -36), col)
			e.Line(-42, 7, -55, 12, 3, 0xd4772b)
			e.Line(-40, 16, -48, 24, 3, 0xd4772b)
		case "pulse":
			for i := range 3 {
				e.Rect(-13+float64(i)*9, 30, 6, 1.7, .8, 0x69dfee)
			}
		case "aster":
			e.Star(-48, -20, 10, 0xab65ef)
			e.Star(26, -38, 8, 0xf387bc)
			e.Line(-28, -25, -38, -38, 4, col)
			e.Line(-20, -31, -26, -45, 4, col)
			e.Dot(-49, -4, 2, 0xf387bc)
		case "panda":
			e.Gradient(m(-40, -14).C(-22, -51, 26, -46, 36, -19).C(47, 11, 19, 42, -8, 44).C(-47, 48, -58, 21, -40, -14), 0x455987, 0x122043)
			e.Fill(m(-35, -36).Q(-17, -53, 4, -46).Q(-17, -44, -35, -36), col)
			e.Gradient(oval(-40, 32, 10, 5), 0xffc5bb, 0xff7991)
		case "riviera":
			e.Gradient(m(-58, -33).Q(-24, -41, 34, -22).Q(48, -12, 38, 13).C(31, 40, -26, 43, -39, 10), 0xff7674, 0xa61350)
			e.Fill(m(-54, -30).Q(-24, -38, 22, -23).Q(-28, -31, -52, -27), 0xffc2a5)
			e.Dot(-44, -22, 2.7, white)
			e.Fill(m(-28, -43).Q(-6, -55, 22, -36).Q(-8, -47, -28, -43), col)
		case "owl":
			e.Gradient(oval(0, 0, 46, 44), 0x183650, 0x68a0c0)
			e.Gradient(oval(0, 0, 40, 39), 0xffcf83, 0xfff8dd)
			e.Gradient(m(-53, -54).Q(-40, -39, -14, -40).Q(18, -43, 35, -17).Q(6, -36, -24, -25).Q(-44, -24, -53, -54), 0x488baa, 0x162645)
		case "pixel":
			e.Rect(-39, -36, 78, 72, 4, 0x192852)
			e.Rect(-35, -33, 70, 66, 3, 0x3578bb)
			e.Rect(-56, -20, 16, 6, 0, 0x43abd6)
			e.Rect(-51, -25, 6, 16, 0, 0x43abd6)
			for j := range 3 {
				e.Rect(float64(j)*10-35, 38, 7, 4, 0, 0x26bfa9)
			}
		case "matcha":
			e.Gradient(oval(0, 0, 44, 42), 0xdbfb65, 0x265533)
			e.Gradient(oval(0, 0, 40, 38), 0x32603a, 0xc4ec5e)
			e.Fill(oval(-37, 31, 10, 5), 0xb3dc51)
			e.Dot(-47, 19, 3.6, 0x539144)
			e.Dot(-52, 28, 2.7, 0x539144)
		case "ink":
			e.Fill(m(-32, -33).Q(-9, -55, 16, -39).Q(-12, -44, -32, -28), col)
			for j := range 3 {
				x := -46 + float64(j)*8
				e.Line(x, 17, x-5, 28, 4, 0xf36b96)
			}
			e.Star(32, -26, 7, 0xf15c78)
		case "mocha":
			e.Gradient(oval(0, 0, 40, 40), 0xe49a62, 0x51242e)
			e.Gradient(m(-29, -40).Q(-7, -56, 12, -50).Q(17, -46, 10, -42).Q(-9, -46, -29, -40), 0xe59456, 0x72382b)
			e.Dot(-44, 14, 3, 0xc37e55)
			e.Dot(-50, 22, 2, 0xc37e55)
			e.Dot(-39, 25, 2, 0xc37e55)
		case "cosmos":
			e.Gradient(oval(0, 0, 40, 39), 0x242663, 0x9479ff)
			e.Gradient(m(-36, -9).C(-86, -9, -25, 51, 33, 32).Q(51, 25, 35, 12).C(48, 36, -74, 1, -36, -9), 0xf5679b, 0xffc398)
			e.Star(-43, -29, 9, 0x9a6df6)
			e.Dot(31, -32, 4, 0xf7789e)
		}
	}
}
