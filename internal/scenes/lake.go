// Package scenes renders the two original, time-based break illustrations.
// All dimensions use the same 500 by 200 design space.
package scenes

import (
	"lookawaygo/internal/paint"
	"math"
)

const Cycle = 8.0
const tau = math.Pi * 2

var m = paint.M

type scene struct {
	paint.Canvas
	night, depth bool
	phase        float64
}

func (s scene) tone(day, night int) int {
	if s.night {
		return night
	}
	return day
}
func (s scene) oval(x, y, w, h float64, ink int) { s.Fill(paint.Oval(x, y, w, h), ink) }

func (s scene) sky(x, y, r float64, top, bottom int) {
	s.Gradient(paint.Box(0, 0, 500, 152, 0), s.tone(top, 0x172444), s.tone(bottom, 0x827daf))
	if s.night {
		for i := range 43 {
			u := float64((i*137 + 71) % 498)
			v := float64((i*i*11 + 29) % 96)
			flicker := .4 + .45*math.Sin(float64(i)*3+s.phase*tau)
			color := paint.Mix(0x7274a1, 0xfffcec, flicker)
			if i%7 == 0 {
				s.Star(u, v, 2.5, color)
			} else {
				s.Dot(u, v, .65, color)
			}
		}
	}
	if s.depth {
		s.glow(x, y, 3.6*r, 3.6*r, s.tone(0xffed9b, 0xb2dbff), .86)
	}
	for i := 6; !s.depth && i >= 1; i-- {
		a := float64(i) / 6
		sky := paint.Mix(s.tone(top, 0x172444), s.tone(bottom, 0x827daf), y/152)
		s.Dot(x, y, r*(1+.9*a), paint.Mix(sky, s.tone(0xffedbd, 0xbddeff), (.35-.28*a)))
	}
	s.Dot(x, y, r, s.tone(0xfff7cb, 0xfff6dc))
	if s.night {
		s.Dot(x-5, y+5, 2.2, 0xf4dfcb)
		s.Dot(x+3, y-9, 3.2, 0xf4dfcb)
		s.Dot(x-7, y-5, 1.1, 0xf4dfcb)
	}
}
func (s scene) cloud(x, y, k float64) {
	c := s.Local(x, y, k, 1)
	c.Fill(m(-39, 0).Q(-39, -4, -27, -4).Q(-19, -15, -8, -11).C(1, -30, 22, -22, 23, -9).Q(36, -11, 37, -3).Q(51, -3, 52, 0), s.tone(0xfff5df, 0x7475a3))
}
func (s scene) bird(x, y, k, angle float64) {
	c := s.Local(x, y, k, 1)
	f := math.Sin(angle) * 4
	c.Fill(m(-10, -3+f).Q(-4, -5+f/2, 0, -1).Q(4, -5+f/2, 10, -4+f).Q(4, -3+f/2, 0, 2).Q(-4, -2+f/2, -10, -3+f), s.tone(0x284765, 0xc5d4f1))
}
func (s scene) pine(x, y, h float64, ink int) {
	c := s.Local(x, y, h/100, 1)
	c.Rect(-1.8, -38, 3.6, 38, 1, ink)
	c.Fill(m(0, -100).L(-11, -68).L(-6, -70).L(-17, -46).L(-10, -49).L(-22, -23).L(-14, -26).L(-25, -8).Q(-2, -3, 25, -8).L(14, -26).L(21, -22).L(10, -48).L(17, -45).L(6, -71).L(11, -67), ink)
	if s.depth && h > 21 {
		c.Fill(m(0, -99).L(11, -68).L(6, -70).L(16, -47).L(10, -49).L(21, -23).L(14, -26).L(24, -9).L(0, -8).L(10, -20).L(0, -18).L(8, -40).L(0, -38), paint.Mix(ink, s.tone(0x69d5b0, 0x91b8e2), .24))
	}
}
func (s scene) lake() {
	t := s.tone
	a := s.phase * tau
	if s.depth {
		// The camera eases forward and returns along the same path.
		zoom := .027 * (1 - math.Cos(a))
		s.Canvas = s.Local(-270*zoom, -115*zoom, 1+zoom, 1)
		s.sky(305, 71, 31, 0x389edc, 0xffce8b)
	} else {
		s.sky(305, 71, 31, 0x61c1e5, 0xffd898)
	}
	for _, p := range [][3]float64{{54, 58, .74}, {175, 31, .54}, {402, 56, .76}, {356, 83, .40}} {
		s.cloud(p[0]+10*math.Sin(a+p[0]), p[1], p[2])
	}
	// Successive mountain ridges converge on the open pass in the distance.
	s.Gradient(m(-1, 90).L(53, 57).L(80, 78).L(143, 36).L(208, 84).L(236, 73).L(294, 108).L(323, 89).L(347, 96).L(409, 46).L(460, 82).L(501, 53).L(501, 132).L(-1, 132), t(0x6f9cc3, 0x535982), t(0xb6d3d6, 0x8481a2))
	s.Fill(m(83, 78).L(143, 36).L(181, 64).L(159, 56).L(163, 65).L(146, 53).L(132, 70).L(133, 58).L(114, 66).L(119, 58), t(0xfff5df, 0xb0c1de))
	s.Fill(m(373, 75).L(409, 46).L(450, 75).L(425, 65).L(427, 72).L(408, 56).L(397, 69).L(398, 62), t(0xfff5df, 0xb0c1de))
	s.Fill(m(143, 36).L(208, 84).L(237, 73).L(281, 100).L(204, 102).L(161, 72).L(171, 78), t(0x6894b8, 0x52527d))
	if s.depth {
		s.Gradient(m(143, 36).L(190, 72).L(167, 59).L(170, 68).L(148, 51).L(150, 63), t(0xf4ffff, 0xb8cce7), t(0x7192bb, 0x555f87))
		s.Fill(m(409, 46).L(466, 87).L(437, 76).L(439, 82).L(413, 59).L(419, 71), t(0x6085ab, 0x474d77))
		s.Fill(m(143, 36).L(117, 69).L(122, 58).L(107, 69), t(0xffefcf, 0xc0cae0))
		s.glow(290, 94, 170, 52, t(0xffebbc, 0xaaa0e6), .6)
	}
	s.Fill(m(0, 74).Q(61, 56, 120, 92).Q(173, 72, 203, 95).L(257, 111).Q(345, 94, 391, 84).L(437, 56).L(501, 78).L(501, 124).L(0, 124), t(0x5393a8, 0x384674))
	s.Gradient(m(0, 81).Q(102, 85, 141, 104).L(217, 109).L(262, 121).Q(375, 107, 400, 94).Q(468, 73, 501, 88).L(501, 129).L(0, 129), t(0x2c798a, 0x263865), t(0x4a9895, 0x4a5788))
	// Bands of reflected sky, moving glints and a slowly rocking sail.
	s.Gradient(paint.Box(0, 121, 500, 80, 0), t(0x94e0d9, 0x647cb3), t(0x239ca9, 0x203967))
	s.water(121, 200)
	s.glow(305, 149, 64, 84, t(0xffe788, 0xaad7fb), .55)
	for i := range 26 {
		y := 123 + float64(i)*2.82
		u := float64(i) * 2.4
		w := (26 + .55*float64(i)) * (.54 + .44*math.Cos(2*a+u))
		x := 305 + math.Sin(u+a)*11
		s.Rect(x-w, y, 2*w, 1.45, 1, t(0xffeca7, 0xb1d6f2))
	}
	for i := range 35 {
		x := float64((i*139)%500) + math.Cos(float64(i)+a)*6
		y := 127 + float64((i*47)%68)
		s.Rect(x, y, 6+float64(i%9)*2, 1.2, .6, t(0xb5eae0, 0x6a89b6))
	}
	for side := range 2 {
		dir := 1. - 2*float64(side)
		end := 500 * float64(side)
		edge := s.Local(end, 0, 1, dir)
		col := t(0x196574, 0x17274e)
		edge.Fill(m(-1, 85).Q(64, 98, 103, 120).Q(153, 121, 192, 133).L(-1, 133), col)
		edge.Fill(m(-1, 133).L(193, 133).L(107, 137).L(0, 149), t(0x52aba8, 0x395582))
		for i := range 19 {
			x := float64(i) * 8.8
			h := (17 + float64((i*13+5*side)%21)) * (1.31 - x/151)
			s.pine(end+dir*x, 118+x*.087, h, col)
		}
	}
	if s.depth {
		x := 228 + 26*math.Sin(a-.4)
		s.glow(x, 157, 28, 4, t(0x14475b, 0x132446), .95)
		for j := range 18 {
			d := float64(j)
			dx := math.Sin(d*2+a) * (1 + d*.18)
			ink := paint.Mix(t(0xffc58e, 0xd9dcff), t(0x30999f, 0x283964), .32+.037*d)
			s.Rect(x-14+dx+d*.65, 158+d*1.7, 28-1.2*d, 1.2, .6, ink)
		}
	}
	sail := s.Local(228+26*math.Sin(a-.4), 155+1.1*math.Sin(3*a), .93, 1)
	sail.Fill(m(-17, -4).L(19, -5).L(12, 1).L(-11, 1), t(0x174966, 0x101b40))
	sail.Line(-1, -37, -1, -4, 1.5, t(0x314768, 0xd8def0))
	sail.Fill(m(-3, -36).Q(-18, -23, -18, -9).L(-3, -8), 0xfffbea)
	sail.Fill(m(1, -33).L(1, -8).L(16, -9), 0xff8c59)
	if s.depth {
		sail.Gradient(m(-3, -36).Q(-12, -21, -14, -10).L(-3, -8), 0xfffdea, 0xffc778)
		sail.Gradient(m(1, -33).L(1, -8).L(11, -8), 0xffd77c, 0xf45227)
		sail.Line(-15, -4, 16, -5, .9, 0xffc569)
	}
	sail.Fill(m(-1, -36).L(-10, -34).L(-1, -32), 0xf55f48)
	sail.Rect(-12, 3, 26, 1.5, .7, 0xf9e7c3)
	for side := range 2 {
		dir := 1. - 2*float64(side)
		end := 500 * float64(side)
		edge := s.Local(end, 0, 1, dir)
		if s.depth {
			dx := -7 * (1 - math.Cos(a))
			edge = edge.Local(dx, 0, 1, 1)
		}
		edge.Fill(m(-1, 143).C(52, 160, 70, 152, 128, 179).L(178, 200).L(-1, 200), t(0x185961, 0x142540))
		for i := range 8 {
			x := float64(i) * 15.5
			h := (1.14 - x/140) * (69 + float64((i*57+side*20)%33))
			tree := s
			tree.Canvas = edge
			tree.pine(x, 167+x*.16, h, t(0x104657, 0x111e39))
		}
		edge.Fill(m(-2, 156).Q(23, 143, 51, 175).Q(91, 180, 125, 201).L(-2, 201), t(0x122f43, 0x0c172e))
		for i := range 17 {
			x := float64((i*47 + 9*side) % 123)
			y := 176 + x*.21 + float64(i%4)*2
			h := float64(7 + (i*13+side)%16)
			ink := []int{t(0x18636c, 0x152445), t(0x24747a, 0x233a60), t(0x3e9083, 0x35537c)}[i%3]
			edge.Fill(m(x, y).Q(x-h*.51, y-h*.43, x-h*.51, y-h).Q(x+1, y-h*.7, x, y).Q(x+1, y-h*.85, x+h*.49, y-h*.79).Q(x+h*.39, y, x, y), ink)
			if i%4 == 0 {
				edge.Dot(x+3, y-6, 1.8, t(0xffbc6e, 0xffdb93))
			}
		}
	}
	for i, p := range [][3]float64{{245, 54, .8}, {265, 46, .54}, {224, 46, .64}, {234, 34, .39}} {
		s.bird(p[0]+24*math.Sin(a), p[1]+5*math.Sin(2*a+float64(i)), p[2], a*6+float64(i))
	}
}
