package scenes

import (
	"lookawaygo/internal/paint"
	"math"
)

func (s scene) park() {
	t := s.tone
	a := s.phase * tau
	s.sky(132, 59, 27, 0x73d1dd, 0xffe6bb)
	s.cloud(64+15*math.Sin(a), 47, .8)
	s.cloud(296+12*math.Sin(a+.8), 39, .48)
	s.cloud(449+10*math.Sin(a), 76, .66)
	// Repeat the distant skyline with a much smaller apparent velocity
	// than the railings, passing trees and paving in the foreground.
	s.Fill(m(0, 105).Q(69, 50, 178, 94).Q(212, 72, 302, 98).Q(420, 60, 500, 88).L(500, 126).L(0, 126), t(0x95c6b8, 0x575985))
	for i := -1; i < 25; i++ {
		x := float64(i*26) - s.phase*78
		j := (i + 3) % 3
		height := float64([]int{32, 46, 21}[j])
		color := []int{t(0x85b4b2, 0x434d79), t(0x6ba6ae, 0x34416e), t(0x9bbeb2, 0x555c85)}[j]
		s.Rect(x, 122-height, 23, height, 1, color)
		if j == 1 {
			s.Rect(x+2, 118-height, 13, 5, 1, color)
		}
		for k := range 3 {
			s.Rect(x+3+6*float64(k), 129-height, 2.4, 5, .4, t(0xd0dec7, 0xffdc9b))
			s.Rect(x+3+6*float64(k), 138-height, 2.4, 5, .4, t(0xbad8c8, 0x7887aa))
		}
	}
	s.Fill(m(0, 108).Q(28, 98, 55, 106).Q(101, 87, 135, 106).Q(205, 94, 239, 109).Q(341, 96, 386, 108).Q(460, 91, 501, 98).L(501, 127).L(0, 127), t(0x448e80, 0x204866))
	s.Gradient(paint.Box(0, 117, 500, 33, 0), t(0x9de2d7, 0x778ac4), t(0x65b9b4, 0x284879))
	s.water(117, 145)
	for i := range 20 {
		x := float64(i*157%500) + math.Sin(2*a+float64(i))*5
		s.Rect(x, 119+float64(i*13%19), 14, 1, .5, t(0xc4eee2, 0xb8c2dc))
	}
	for i := range 4 {
		s.tree(float64(i)*235-35-s.phase*235, 144, .84, true)
	}
	s.Rect(0, 145, 500, 56, 0, t(0xffd7a2, 0x69739a))
	s.Rect(0, 145, 500, 4, 0, t(0xf3b080, 0x565f87))
	rail := t(0x2b6d71, 0x11233f)
	for i := range 17 {
		x := float64(i*40) - math.Mod(s.phase*120, 40)
		s.Rect(x, 123, 3, 22, 1, rail)
	}
	s.Rect(0, 122, 500, 3, 1, rail)
	s.Rect(0, 131, 500, 1.4, .7, rail)
	for i := range 4 {
		x := float64(i)*340 - 22 - s.phase*340
		s.lamp(x, 148)
		s.tree(x+93, 151, 1.02, false)
	}
	if s.depth {
		s.promenade()
	}
	for i := 0; !s.depth && i < 14; i++ {
		x := float64(i)*40 - math.Mod(480*s.phase, 40)
		s.Fill(m(x, 152).L(x+1, 152).L(x-16, 190).L(x-18, 190), t(0xf4ba8e, 0x56658d))
	}
	s.Rect(0, 187, 500, 14, 0, t(0xe99769, 0x46517a))
	s.Rect(0, 190, 500, 10, 0, t(0x206962, 0x123251))
	for i := range 24 {
		x := float64(i)*24 - math.Mod(480*s.phase, 48)
		s.oval(x, 196, 18, 7+float64(i%2)*3, t(0x398d73, 0x204361))
	}
	s.glow(254, 175, 66, 9, t(0x74392b, 0x10122e), .5)
	s.walker(250, 173)
	// Wind-blown leaves, each with a separate trajectory.
	for i := range 10 {
		n := float64(i)
		f := math.Mod(s.phase+n*.381966, 1)
		x := math.Mod(545+n*149-66*f+math.Cos(12*f+n)*9, 550) - 25
		y := -10 + 220*f
		leaf := s.Local(x, y, .68+.24*math.Cos(a*3+n), 1)
		h := math.Sin(a*3+n) * 5
		leaf.Fill(m(-6, h).Q(-2, -5, 6, -h).Q(2, 6, -6, h), []int{0xf4964f, 0xffdd85, 0xf46a49}[i%3])
	}
}
func (s scene) tree(x, y, k float64, distant bool) {
	t := s.tone
	c := s.Local(x, y, k, 1)
	base, mid, light := t(0x197b71, 0x123659), t(0x389c72, 0x1b5670), t(0x83cb71, 0x307483)
	if distant {
		base, mid, light = t(0x408d7c, 0x244766), t(0x68ad73, 0x346280), t(0xadd66e, 0x478298)
	}
	if s.depth {
		shade := s
		shade.Canvas = c
		c.Gradient(paint.Oval(-17, -78, 32, 33), mid, base)
		c.Gradient(paint.Oval(15, -85, 32, 34), mid, base)
		c.Gradient(paint.Oval(0, -106, 37, 38), light, base)
		c.Gradient(paint.Oval(-24, -94, 25, 27), light, mid)
		shade.glow(-18, -121, 39, 33, t(0xe4fa78, 0x74bbcb), .53)
		shade.glow(19, -75, 35, 38, t(0x074d56, 0x0a213a), .62)
	} else {
		c.Dot(-18, -77, 31, base)
		c.Dot(16, -83, 31, base)
		c.Dot(0, -108, 36, mid)
		c.Dot(15, -93, 26, mid)
		c.Dot(-23, -86, 20, mid)
		c.Dot(-11, -119, 21, light)
		c.Dot(-26, -108, 14, light)
		c.Dot(3, -122, 13, light)
	}
	for i := range 8 {
		c.Dot(float64(i*17%40-19), -108+float64(i*7%32), 2.5, light)
	}
	trunk := t(0x215966, 0x122640)
	c.Fill(m(-5, 0).L(-2, -60).L(-24, -84).L(-2, -68).L(0, -105).L(3, -54).L(23, -77).L(5, -47).L(6, 0), trunk)
	c.Fill(m(-51, 0).Q(-48, -21, -31, -14).Q(-18, -40, 1, -16).Q(20, -27, 32, -10).Q(38, -15, 48, 0), base)
}
func (s scene) lamp(x, y float64) {
	c := s.Local(x, y, 1, 1)
	ink := s.tone(0x1b485a, 0x101b36)
	c.Rect(-2, -85, 4, 85, 1, ink)
	c.Rect(-5, -13, 10, 13, 2, ink)
	if s.night {
		if s.depth {
			s.glow(x, y-92, 46, 51, 0xffc569, .76)
		} else {
			c.Dot(0, -92, 16, 0x9c8184)
		}
	}
	c.Fill(m(-10, -102).L(10, -102).L(6, -81).L(-6, -81), ink)
	c.Fill(m(-7, -99).L(7, -99).L(4, -84).L(-4, -84), 0xffedaf)
	c.Fill(m(-13, -101).L(0, -111).L(13, -101), ink)
	c.Dot(0, -110, 2, ink)
	if s.depth {
		c.Line(-1, -78, -1, -14, 1, 0x577281)
		if s.night {
			s.glow(x, y-92, 21, 24, 0xffe9aa, .94)
		}
	}
}

// The stance foot advances with the paving. The swing foot clears the
// ground before the next heel strike. Solve the knee from both bone lengths.
func (s scene) walker(x, y float64) {
	f := math.Mod(s.phase*8, 1)
	a := f * tau
	c := s.Local(x, y, 1, 1)
	lift := math.Sin(a) * math.Sin(a)
	hip := -60 - 2.2*lift
	c.Fill(paint.Oval(0, 1, 39-2*lift, 4.8), s.tone(0xc48469, 0x323959))
	skin := 0xbe6548
	navy := 0x182748
	leg := func(shift float64, ink, shoe int) {
		u := math.Mod(f+shift, 1)
		dx, dy := 15-60*u, -6.
		angle := 0.
		if u > .5 {
			z := (u - .5) * 2
			dx = -15 + 30*z*z*(3-2*z)
			dy -= 12 * math.Sin(z*math.Pi)
			angle = .63 * math.Sin(2*z*math.Pi) * math.Sin(z*math.Pi)
		}
		h := dy - hip
		d := math.Hypot(dx, h)
		bend := math.Sqrt(max(0., 28.6*28.6-d*d/4))
		kx, ky := dx/2+bend*h/d, hip+h/2-bend*dx/d
		c.Line(0, hip, kx, ky, 13, ink)
		c.Line(kx, ky, dx, dy-3, 10, ink)
		if s.depth {
			c.Line(1, hip, kx+1, ky, 6, paint.Mix(ink, 0x83b5ff, .19))
			c.Line(kx+1, ky, dx+1, dy-6, 4, paint.Mix(ink, 0x9db6ff, .2))
		}
		c.Line(dx, dy-5, dx, dy, 7, 0xffefcb)
		foot := c.Local(dx, dy, 1, 1)
		ty := 11 * angle
		foot.Fill(m(-5, 0).L(2, -1).Q(6, 3+ty, 11, 2+ty).Q(15, 2+ty, 14, 6+ty).L(-5, 6), shoe)
		foot.Line(-5, 5, 13, 5+ty, 2, 0xfff2da)
	}
	arm := func(swing float64, ink int) {
		ax, ay := 4., hip-34
		ex, ey := ax+16*math.Sin(swing), ay+21*math.Cos(swing)
		hx, hy := ex+19*math.Sin(swing+.46), ey+19*math.Cos(swing+.46)
		c.Line(hx, hy, hx+2, hy+3, 7, skin)
		c.Line(ax, ay, ex, ey, 11, ink)
		c.Line(ex, ey, hx, hy, 9, ink)
		if s.depth {
			c.Line(ax-2, ay, ex-2, ey, 6, paint.Mix(ink, 0xd0401b, .35))
			c.Line(ax+2, ay, ex+2, ey, 3, paint.Mix(ink, 0xfffcd8, .48))
			c.Line(ex+2, ey, hx+2, hy, 3, paint.Mix(ink, 0xfffacc, .48))
		}
	}
	swing := .83 * math.Cos(a)
	arm(swing, 0xd26732)
	leg(.5, 0x334268, 0xbe4837)
	leg(0, navy, 0xed5137)
	b := c.Local(0, hip, 1, 1)
	// Backpack, hood and windbreaker.
	b.Rect(-20, -39, 18, 34, 7, navy)
	b.Rect(-23, -28, 11, 20, 4, 0x267476)
	b.Rect(-21, -24, 7, 2, 1, 0x55c3a3)
	b.Line(5, -48, 4, -39, 9, skin)
	b.Fill(m(-14, -2).Q(-8, -22, -10, -31).Q(-10, -47, 5, -46).Q(16, -42, 16, -20).L(13, 2).Q(-1, 5, -14, -2), 0xffa42b)
	if s.depth {
		b.Gradient(m(-14, -2).Q(-8, -22, -10, -31).Q(-10, -47, 5, -46).Q(16, -42, 16, -20).L(13, 2).Q(-1, 5, -14, -2), 0xffdd66, 0xef5c21)
		b.Fill(m(6, -44).Q(15, -41, 16, -20).L(13, 1).L(9, 2).Q(12, -28, 6, -44), 0xffbf4b)
		b.Line(11, -36, 13, -22, 1.5, 0xffeb9f)
	}
	b.Fill(m(-15, -43).Q(-6, -51, 7, -44).L(-10, -28), 0xffce53)
	b.Line(-9, -39, 7, -42, 5, 0x165357)
	b.Line(7, -42, 11, -20, 4.3, 0x165357)
	b.Line(11, -20, -10, -13, 4, 0x165357)
	b.Line(-12, -1, 12, 1, 3, 0xc3552b)
	arm(-swing, 0xffc349)
	// Head, ear, fringe, nose and hair tied behind the head.
	b.Dot(3, -57, 12, navy)
	b.Dot(-8, -65+1.2*math.Sin(2*a), 7, navy)
	b.Fill(m(3, -65).Q(15, -67, 16, -58).L(19, -54).L(16, -53).Q(16, -45, 8, -47).L(1, -51), 0xdd8661)
	b.Dot(4, -55, 2.6, 0xf09d76)
	b.Fill(m(-6, -59).Q(2, -77, 16, -66).Q(13, -61, 7, -61).L(4, -56).L(0, -52), navy)
	if s.depth {
		b.Fill(m(-7, -60).Q(0, -77, 16, -66).Q(12, -70, 0, -62), 0x435886)
		b.Line(-11, -67, -8, -69, 1.3, 0x526a90)
		b.Line(11, -60, 14, -60, .9, navy)
	}
	b.Dot(13, -58, .96, navy)
	b.Line(-1, -45, 9, -43, 5, 0xf1503d)
	b.Fill(m(1, -46).Q(-7, -45, -15, -50).Q(-24, -55-2*math.Cos(2*a), -35, -50+4*math.Sin(2*a)).Q(-24, -46, -19, -46).Q(-9, -38, 1, -43), 0xf56142)
}
