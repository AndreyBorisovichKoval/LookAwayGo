package scenes

import (
	xdraw "golang.org/x/image/draw"
	"image"
	"image/draw"
	"lookawaygo/internal/eyes"
	"lookawaygo/internal/paint"
	"math"
)

// Supersampling is local to the moving illustration. Text and UI controls
// remain on the monitor's pixel grid at every setting.
func Draw(c paint.Canvas, x, y, width, seconds float64, walk, dark bool, style, quality int) {
	s := scene{Canvas: c.Local(x, y, width/500, 1), night: dark, phase: math.Mod(seconds, Cycle) / Cycle, depth: style == eyes.Sculpted}
	s.Clip(paint.Box(0, 0, 500, 200, 18), func(layer paint.Canvas) {
		s.Canvas = layer
		if quality == eyes.Ultra {
			s.Canvas = paint.New(2*layer.Bounds().Dx(), 2*layer.Bounds().Dy(), 2*layer.Scale)
		}
		if style == eyes.Minimal {
			s.simple(walk)
		} else if walk {
			s.park()
		} else {
			s.lake()
		}
		if quality == eyes.Ultra {
			xdraw.ApproxBiLinear.Scale(layer.RGBA, layer.Bounds(), s.RGBA, s.Bounds(), draw.Src, nil)
		}
	})
}

// A radial falloff in screen space for soft highlights and cast shadows.
func (s scene) glow(x, y, rx, ry float64, ink int, amount float64) {
	if !s.depth {
		return
	}
	rect := image.Rect(s.X(x-rx), s.Y(y-ry), s.X(x+rx), s.Y(y+ry)).Intersect(s.Bounds())
	cx, cy := s.X(x), s.Y(y)
	sx, sy := 1/(s.Scale*rx), 1/(s.Scale*ry)
	r, g, b := ink>>16, ink>>8&255, ink&255
	for j := rect.Min.Y; j < rect.Max.Y; j++ {
		dy := float64(j-cy) * sy
		for i := rect.Min.X; i < rect.Max.X; i++ {
			dx := float64(i-cx) * sx
			d := 1 - dx*dx - dy*dy
			if d <= 0 {
				continue
			}
			w := int(256 * amount * d * d)
			off := s.PixOffset(i, j)
			q := s.Pix[off : off+4]
			if q[3] != 255 {
				continue
			}
			q[0] += byte((r - int(q[0])) * w >> 8)
			q[1] += byte((g - int(q[1])) * w >> 8)
			q[2] += byte((b - int(q[2])) * w >> 8)
		}
	}
}

func (s scene) water(line, limit int) {
	if !s.depth {
		return
	}
	// Reflected mountain silhouettes. Displace horizontal strips with
	// independent small waves, attenuating their contrast towards shore.
	for y := max(0, s.Y(float64(line))); y < min(s.Bounds().Dy(), s.Y(float64(limit))); y++ {
		depth := float64(y-s.Y(float64(line))) / s.Scale
		a := tau * s.phase
		sx := int((1 + depth*.12) * (math.Sin(depth*1.4+2*a) + .5*math.Sin(depth*3-a)) * s.Scale)
		srcY := s.Y(float64(line) - 2 - depth*.8 + math.Sin(depth*.5+a))
		if srcY < 0 || srcY >= y {
			continue
		}
		w := int(118 * math.Exp(-depth/75))
		for x := max(0, -sx); x < min(s.Bounds().Dx(), s.Bounds().Dx()-sx); x++ {
			src := s.Pix[srcY*s.Stride+(x+sx)*4:]
			dst := s.Pix[y*s.Stride+x*4:]
			for i := range 3 {
				dst[i] += byte((int(src[i]) - int(dst[i])) * w >> 8)
			}
		}
	}
}
func (s scene) simple(walk bool) {
	t := s.tone
	a := s.phase * tau
	s.Clear(t(0xe4f4f2, 0x12243f))
	if walk {
		s.Rect(0, 173, 500, 27, 0, t(0xc9e6e5, 0x263b5e))
		for i := range 10 {
			s.Rect(64*float64(i)-math.Mod(8*s.phase, 1)*64, 184, 27, 2, 1, t(0x86c9be, 0x405e86))
		}
		s.walker(250, 173)
		return
	}
	s.Dot(312, 69, 31, t(0xffbf55, 0xfff5ce))
	s.Fill(m(0, 125).L(146, 42).L(290, 125).L(411, 65).L(500, 125).L(500, 201).L(0, 201), t(0x80bac6, 0x35527c))
	s.Fill(m(0, 102).Q(250, 170, 500, 96).L(500, 201).L(0, 201), t(0x23968a, 0x25606b))
	s.bird(238+30*math.Sin(a), 52+9*math.Cos(a), 1.4, 6*a)
	s.bird(207+30*math.Sin(a), 40+9*math.Cos(a), 1, 6*a+1)
}

func (s scene) promenade() {
	t := s.tone
	s.Gradient(paint.Box(0, 149, 500, 41, 0), t(0xf3bc8a, 0x4d6282), t(0xffdfae, 0x8490a9))
	// Ground-plane perspective. At foot height a paving tile moves 60
	// design units per second, matching the stance phase of the walk.
	for i := -10; i < 11; i++ {
		x := float64(i)*48 - math.Mod(s.phase*480, 48)
		s.Fill(m(250+x*.70, 149).L(251+x*.70, 149).L(251.6+x*1.2, 190).L(250+x*1.2, 190), t(0xe6a678, 0x4e6081))
	}
	for _, y := range []float64{152, 162, 177} {
		s.Rect(0, y, 500, 1, 0, t(0xe6a678, 0x546683))
	}
	for i := range 4 {
		x := float64(i)*340 - 22 - s.phase*340
		if s.night {
			s.glow(x, 160, 94, 26, 0xffcb82, .68)
		} else {
			s.glow(x+124, 154, 132, 22, 0xa9685c, .55)
		}
	}
}
