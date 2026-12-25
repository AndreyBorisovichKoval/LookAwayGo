package eyes

import (
	"math"

	"lookawaygo/internal/paint"
)

// Periodic noise in turns. Integer scales keep the seam at the back of the
// polar grid invisible. Each style has a stable phase, even after resizing.
var grain = func() [1024]float64 {
	var grid [1024]float64
	x := uint32(24051986)
	for i := range grid {
		x ^= x << 13
		x ^= x >> 17
		x ^= x << 5
		grid[i] = float64(x)/2147483648 - 1
	}
	return grid
}()

func strands(turn float64, n int) float64 {
	x := (turn + 2) * float64(n)
	i := int(x)
	t := x - float64(i)
	a, b := grain[i&(n-1)], grain[(i+1)&(n-1)]
	return a + (b-a)*t*t*(3-2*t)
}

func (v *Pair) color(x, y, step float64) int {
	g := v.mat
	if v.minimal {
		return paint.Mix(g.edge, white, smooth(.5+(.202-math.Sqrt(sq(x+.27)+sq(y+.38)))/step))
	}
	r := math.Sqrt(x*x + y*y)
	a := math.Atan2(y, x) / (2 * math.Pi)
	aa := max(step, .0015)
	// Signed distances keep the noncircular pupils and inlaid symbols
	// antialiased even for a small gallery thumbnail.
	pupil := r - .49
	mark, ink := 0., 0
	switch v.id {
	case "lynx":
		pupil = (math.Abs(x)*1.8 + y*y*.63 - .37) * .56
	case "panda", "mocha":
		pupil = r - .64
	case "matcha":
		pupil = math.Sqrt(sq(max(0, math.Abs(x)-.38))+y*y) - .23
	case "pulse":
		pupil = math.Sqrt(x*x+sq(max(0, math.Abs(y)-.27))) - .26
	case "pixel":
		pupil = max(math.Abs(x), math.Abs(y)) - .41
	case "aster":
		c := (x*x - y*y) / max(.00001, r*r)
		edge := .275 + .295*sq(sq(sq(c)))
		mark = smooth(.5 + (edge-r)/(aa*1.6))
		ink = paint.Mix(0xffc471, 0xfffce1, .72-.58*y)
	case "cosmos":
		d := min(.63-r, math.Sqrt(sq(x+.19)+sq(y+.12))-.60)
		mark = smooth(.5 + d/aa)
		ink = paint.Mix(0x46bafa, 0xc2fff9, .65-.6*x+.4*y)
	}
	// A field of curved bundles, fine filaments and broken ridges. Suppress
	// frequencies beyond one strand per two pixels at this output size.
	col := 0
	if pupil > -aa {
		turn := a + float64(g.edge&255)*.0019
		fan := strands(turn, 16)
		spoke := turn + (.5-r)*(.013*fan+.004*strands(turn, 32)) + .0015*strands(turn+r*.055, 64)
		coarse := strands(spoke, 64)
		fine := strands(spoke+.002*r, 256)
		density := r / step
		fibers := .043*fan + .13*coarse*smooth(density/23)
		fibers += .175 * fine * smooth(density/72)
		if density > 48 {
			fibers += .13 * strands(spoke-.009*r+.005, 512) * smooth((density-48)/105)
		}
		if density > 132 {
			fibers += .105 * strands(spoke+.0009*r, 1024) * smooth((density-132)/144)
		}
		fold := pupil - .085 - .038*fan - .024*coarse - .009*fine
		collar := max(0, 1-math.Abs(fold)*20)
		rays := smooth((.99-r)*8) * smooth(pupil*19)
		light := .335 + .32*y + .072*x + .048*fan + .125*collar + fibers*rays
		light += .185 * max(0, 1-sq((r-.76)*5.2))
		col = paint.Mix(g.deep, g.light, light)
		// Limbal band of the iris and the narrow pigmented pupillary rim.
		col = paint.Mix(col, 0x07162c, .84*smooth((r-.835+.012*coarse)*7.1)+.55*smooth(1-pupil*21))
		spark := max(0, fine+.36*coarse-.12) * rays
		col = paint.Mix(col, 0xfff4ca, (.30*collar+.34*(.35+max(0, y))*spark)*smooth(density/85))
	}
	if pupil < aa {
		// Near-black center and a softly refracted band near its lower edge.
		core := paint.Mix(0x020717, 0x1d2d51, .24+.8*y+.16*x)
		core = paint.Mix(core, g.deep, .30*smooth(1+pupil*11)*smooth((y+.12)*2.2))
		col = paint.Mix(col, core, smooth(.5-pupil/aa))
	}
	if mark > 0 {
		col = paint.Mix(col, ink, mark)
	}

	// The cornea is a continuous glossy surface in front of pupil and
	// iris. A vaulted sky reflection bends across it and fades at the rim.
	sky := smooth((-.145-y-.28*x*x-.07*x)/(.12+aa)) * smooth((1-r)*5)
	fresnel := smooth((r - .81) / .2)
	col = paint.Mix(col, 0x98ccf6, sky*(.11+.23*max(0, 1-sq(x+.35)-sq(y+.65)*3))+.14*fresnel)
	arc := max(0, 1-math.Abs((r-.855)*30)) * smooth((y-.39)*2.5)
	rim := max(0, 1-math.Abs((r-.96)*48)) * smooth((.5-x)*1.4)
	col = paint.Mix(col, 0xd6ffff, .54*arc+.23*rim)
	// Elliptic key reflected in curved glass, a pin light, and a much
	// dimmer reflection on the far side. All stay below the display LUT.
	u, w := x+.326, y+.412
	d := math.Sqrt(sq(.86*u-.42*w) + sq(.62*u+1.26*w))
	halo := max(0, 1-d*3.15)
	spec := .255*halo + .57*smooth(.5+(.144-d)/max(.014, aa)) + .22*smooth(.5+(.088-d-.35*w)/max(.025, aa))
	d2 := math.Sqrt(sq(x+.076) + sq(y+.542))
	spec += .86 * smooth(.5+(.052-d2)/max(.011, aa))
	d3 := math.Sqrt(sq(x-.4) + sq(y-.32))
	spec += .31*smooth(1-d3*6) + .54*smooth(.5+(.038-d3)/max(.019, aa))
	return paint.Mix(col, 0xf5fcff, spec)
}
