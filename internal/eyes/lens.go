package eyes

import (
	"image"
	"image/draw"
	"math"
	"runtime"
	"sync"

	"lookawaygo/internal/paint"
)

// Graphics modes are persisted in profiles. Keep zero values for older installs.
const (
	Sculpted = iota
	Classic
	Minimal
)
const (
	Adaptive = iota
	Economy
	High
	Ultra
)

type material struct {
	width, height, radius, tilt, point float64
	edge, deep, light                  int
}

var glass = map[string]material{
	"lagoon":  {39, 37, 29, 0, .05, 0x12345a, 0x006082, 0x35ffdf},
	"lynx":    {41, 24, 25, 9, .68, 0x421b32, 0xb43911, 0xffe052},
	"pulse":   {28, 25, 21, 0, .1, 0x043969, 0x0088ce, 0x71ffff},
	"aster":   {36, 35, 29, 2, .04, 0x31144f, 0x6724b2, 0xff8edb},
	"panda":   {26, 25, 22, 0, .1, 0x151a36, 0x132043, 0x889aca},
	"riviera": {31, 22, 21, 5, .38, 0x82143c, 0x2634b4, 0x6dfbff},
	"owl":     {31, 31, 29, 0, 0, 0x44253a, 0xd85108, 0xffed70},
	"pixel":   {34, 31, 24, 0, .03, 0x242559, 0x344ae9, 0x42fce2},
	"matcha":  {34, 32, 31, 0, .03, 0x154731, 0x5a9f24, 0xf4ff68},
	"ink":     {22, 30, 20, 0, .08, 0x3b153d, 0x572044, 0xff7999},
	"mocha":   {33, 33, 29, 1, .1, 0x441c24, 0x682611, 0xffba52},
	"cosmos":  {32, 31, 30, 0, .05, 0x2c195e, 0x382292, 0xb87aff},
}

// Sculpted eyes share one iris texture. Retain only the
// current reminder's material, static artwork, and reusable frame buffer.
type Pair struct {
	painted                 bool
	previous                Pose
	columns                 []aperture
	id                      string
	mat                     material
	scale                   float64
	dark, minimal, ultra    bool
	base, dst, lens, second *image.RGBA
	classic                 bool
}

func parallel(n, work int, fn func(int, int)) {
	workers := min(12, runtime.GOMAXPROCS(0), 1+work/45000)
	var wg sync.WaitGroup
	for i := 1; i < workers; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); fn(i*n/workers, (i+1)*n/workers) }()
	}
	fn(0, n/workers)
	wg.Wait()
}

func NewPair(id string, width, style, quality int, dark bool, base *image.RGBA) *Pair {
	g := glass[id]
	scale := float64(width) / 240
	if base == nil {
		base = image.NewRGBA(image.Rect(0, 0, width, width/2))
	} else {
		scale *= .925
	}
	c := paint.CanvasFor(base, float64(width)/240)
	v := &Pair{id: id, mat: g, scale: scale, dark: dark, classic: style == Classic, minimal: style == Minimal, ultra: quality == Ultra, base: c.RGBA, dst: image.NewRGBA(c.Bounds())}
	if v.classic {
		v.classicParts(c.Local(120, 60, scale/c.Scale, 1))
		return v
	}
	if v.minimal {
		v.mat.height *= .80
		v.mat.radius *= .70
	} else {
		v.ornaments(c.Local(120, 60, scale/c.Scale, 1))
	}
	v.makeLens()
	return v
}
func (v *Pair) makeLens() {
	size := max(4, int(math.Ceil(v.mat.radius*v.scale))*2+4)
	v.lens = image.NewRGBA(image.Rect(0, 0, size, size))
	r := v.mat.radius * v.scale
	step := 1 / r
	parallel(size, size*size, func(start, end int) {
		for y := start; y < end; y++ {
			dy := (float64(y-size/2) + .5) * step
			for x := 0; x < size; x++ {
				dx := (float64(x-size/2) + .5) * step
				d := dx*dx + dy*dy
				if d > 1+step*2 {
					continue
				}
				value := 0
				if v.ultra && !v.minimal {
					// Supersample the iris once, preserving each 8-bit channel.
					q := step * .28
					a, b := v.color(dx-q, dy-q, step*.6), v.color(dx+q, dy-q, step*.6)
					c, e := v.color(dx-q, dy+q, step*.6), v.color(dx+q, dy+q, step*.6)
					for i := 0; i < 24; i += 8 {
						ch := ((a >> i & 255) + (b >> i & 255) + (c >> i & 255) + (e >> i & 255) + 2) / 4
						value |= ch << i
					}
				} else {
					value = v.color(dx, dy, step)
				}
				off := y*v.lens.Stride + 4*x
				p := v.lens.Pix[off : off+4]
				alpha := int(255*smooth(.5+(1-math.Sqrt(d))/step) + .5)
				for i := 0; i < 3; i++ {
					p[i] = byte((((value>>(16-8*i))&255)*alpha + 127) / 255)
				}
				p[3] = byte(alpha)
			}
		}
	})
}
func sq(x float64) float64 { return x * x }

// Curved top and bottom boundaries share an equator but have independent
// normals. The last pixel at a steep corner also needs horizontal coverage.
type contour struct{ mid, half, up, down, bound float64 }
type aperture struct {
	inner, outer    contour
	u, shade, light float64
}

func (s *contour) distance(y float64) float64 {
	return min(s.bound, (s.half+y-s.mid)*s.up, (s.half-y+s.mid)*s.down)
}

func (g material) section(dx, cy, k, open, seam, rim float64) contour {
	radius := g.width + rim
	bound := radius*k - math.Abs(dx)
	if bound <= -.5 {
		return contour{bound: -1}
	}
	u := dx / (radius * k)
	if bound < .5 {
		u = math.Copysign(max(0, 1-(.5*bound+.25)/(radius*k)), dx)
	}
	z := math.Sqrt(max(0, 1-u*u))
	h := g.height * open
	slope := u * (h*(1-g.point+2*g.point*z) + rim) / (radius * max(.001, z))
	tilt := (g.tilt*.5 - 2*seam*u) / radius
	return contour{
		mid:  cy + k*(seam*z*z+g.tilt*(u-1)/2),
		half: k * z * (h*(1-g.point+g.point*z) + rim),
		up:   1 / math.Sqrt(1+sq(tilt+slope)), down: 1 / math.Sqrt(1+sq(tilt-slope)),
		bound: bound,
	}
}

func (v *Pair) Frame(p Pose) *image.RGBA {
	if v.classic && v.lens == nil {
		copy(v.dst.Pix, v.base.Pix)
		return v.drawSymbol(p)
	}
	// With the lids at rest only pixels touched by the old or new iris
	// can change. Retain the static frame instead of copying a full 4K surface.
	prev := v.previous
	if v.painted && p.Open == prev.Open && (p.Open == 0 || p == prev) {
		return v.dst
	}
	irisOnly := v.painted && p.Open == 1 && prev.Open == 1 && !v.classic
	v.painted, v.previous = true, p
	g, k := v.mat, v.scale
	w, h := v.dst.Rect.Dx(), v.dst.Rect.Dy()
	cx, cy := float64(w)/2-49*k, float64(h)/2
	edge := 3.7
	if v.minimal {
		edge = 2.45
	}
	rim := edge
	if v.dark {
		rim += 1.35
	}
	lo := max(0, int(cx-(g.width+rim)*k))
	hi := min(w/2, int(cx+(g.width+rim)*k)+1)
	if len(v.columns) != hi-lo {
		v.columns = make([]aperture, hi-lo)
	}
	seam := (1 - p.Open) * min(11., g.height*.42) * (1 + .55*p.Open)
	// Compute the common lid geometry once per column for both eyes.
	minY, maxY := float64(h), 0.
	for i := range v.columns {
		dx := float64(i+lo) + .5 - cx
		u := dx / (k * g.width)
		inner := g.section(dx, cy, k, p.Open, seam, 0)
		outer := g.section(dx, cy, k, p.Open, seam, rim)
		if outer.bound >= -.5 {
			minY = min(minY, outer.mid-outer.half-min(5., .5/outer.up))
			maxY = max(maxY, outer.mid+outer.half+min(5., .5/outer.down))
		}
		v.columns[i] = aperture{inner, outer, u, 56*u*u + 7*u, 84 * p.Open * math.Sqrt(max(0, 1-u*u))}
	}
	y0, y1 := max(0, int(minY)), min(h, int(maxY)+1)
	if y0 >= y1 {
		copy(v.dst.Pix, v.base.Pix)
		return v.dst
	}
	shaded := !v.minimal && !v.classic
	invK, invH := 1/k, 1/(k*g.height)
	inv13, inv6 := invK/13, invK/6
	// Copy and paint consecutive rows on the same worker. Keep the lens
	// position in subpixel coordinates right through to the texture sample.
	firstRow, rows := 0, h
	if irisOnly {
		firstRow, rows = y0, y1-y0
	}
	parallel(rows, w*rows, func(start, end int) {
		start, end = start+firstRow, end+firstRow
		stride := v.dst.Stride
		if !irisOnly {
			copy(v.dst.Pix[start*stride:end*stride], v.base.Pix[start*stride:end*stride])
		}
		for side := 0; side < 2; side++ {
			left, first, step, dir := lo, 0, 1, 1.
			lens := v.lens
			if side == 1 {
				left, first, step, dir = w-hi, hi-lo-1, -1, -1
				if v.classic {
					lens = v.second
				}
			}
			offsetX, offsetY := 2.3*dir, -g.tilt*.5
			if v.classic {
				offsetX, offsetY = 0, 0
			}
			fx, fy := float64(w)/2-49*k*dir+(p.LookX+offsetX)*k, cy+(p.LookY+offsetY)*k
			irisX, irisY := int(math.Ceil(fx))-lens.Rect.Dx()/2, int(math.Ceil(fy))-lens.Rect.Dy()/2
			wx, wy := uint64((math.Ceil(fx)-fx)*256+.5), uint64((math.Ceil(fy)-fy)*256+.5)
			lw, lh := uint(lens.Rect.Dx()-1), uint(lens.Rect.Dy()-1)
			ymin, ymax := max(y0, start), min(y1, end)
			xmin, xmax := 0, hi-lo
			if irisOnly {
				dx, dy := int(math.Ceil(math.Abs(prev.LookX-p.LookX)*k))+1, int(math.Ceil(math.Abs(prev.LookY-p.LookY)*k))+1
				xmin, xmax = max(xmin, irisX-left-dx), min(xmax, irisX-left+int(lw)+dx)
				ymin, ymax = max(ymin, irisY-dy), min(ymax, irisY+int(lh)+dy)
			}
			for y := ymin; y < ymax; y++ {
				yy := float64(y) + .5
				row := v.dst.Pix[y*stride+4*left:][:4*(hi-lo)]
				for i := xmin; i < xmax; i++ {
					c := &v.columns[first+i*step]
					x := left + i
					out := row[4*i : 4*i+4]
					top, bottom := (c.inner.half+yy-c.inner.mid)*c.inner.up, (c.inner.half-yy+c.inner.mid)*c.inner.down
					dist := min(c.inner.bound, top, bottom)
					if dist > -.5 && p.Open > 0 && c.inner.half > 0 {
						// Sample only the part exposed by both lids. Premultiplied
						// color keeps the rim free of a dark interpolation fringe.
						var tex uint64
						if xx, yy := x-irisX, y-irisY; uint(xx) < lw && uint(yy) < lh {
							tex = paint.Bilinear(lens.Pix[yy*lens.Stride+4*xx:], lens.Stride, wx, wy)
						}
						rr, gg, bb := int(byte(tex)), int(byte(tex>>32)), int(byte(tex>>16))
						if a := int(tex >> 48); a < 255 {
							tint := 255
							if !v.minimal && !v.classic {
								tint = 249 - int(c.shade+41*sq((yy-c.inner.mid)*invH))
							}
							rr += (tint*(255-a) + 127) / 255
							gg += (min(255, tint+6)*(255-a) + 127) / 255
							bb += (min(255, tint+15)*(255-a) + 127) / 255
						}
						if shaded && dist < 13*k {
							// Soft occlusion from the upper lid and a narrow, cool
							// lower tear line that disappears when the lids touch.
							f := 256 - int(104*sq(max(0, 1-top*inv13))+48*sq(max(0, 1-bottom*inv6)))
							rr, gg, bb = rr*f>>8, gg*f>>8, bb*f>>8
							if bottom < 2*k {
								light := int(c.light * max(0, 1-math.Abs(bottom*invK-.97)*1.6))
								rr += (173 - rr) * light >> 8
								gg += (222 - gg) * light >> 8
								bb += (246 - bb) * light >> 8
							}
						}
						if dist < .5 {
							f := min(dist+.5, c.inner.half*2)
							rr = rr + int(float64((g.edge>>16)-rr)*(1-f))
							gg = gg + int(float64((g.edge>>8&255)-gg)*(1-f))
							bb = bb + int(float64((g.edge&255)-bb)*(1-f))
						}
						out[0], out[1], out[2], out[3] = byte(rr), byte(gg), byte(bb), 255
						continue
					}
					if irisOnly {
						continue
					}
					outer := c.outer.distance(yy)
					if outer <= -.5 {
						continue
					}
					border := g.edge
					if !v.minimal && !v.classic {
						t := (outer/k - rim + edge) / edge
						if t > 0 && t < 1 {
							border = paint.Mix(g.edge, g.light, (.18-.085*c.u+.16*max(0, (c.outer.mid-yy)/(c.outer.half+1)))*4*t*(1-t))
						}
					}
					if v.dark && outer < 1.35*k+.5 {
						border = paint.Mix(border, 0xf1fbff, .5-outer+1.35*k)
					}
					coverage := min(1., outer+.5)
					if coverage < 1 {
						a := int(coverage*255 + .5)
						for j := range 3 {
							out[j] = byte(((border>>(16-8*j)&255)*a + int(out[j])*(255-a) + 127) / 255)
						}
						out[3] = byte(a + (int(out[3])*(255-a)+127)/255)
					} else {
						out[0], out[1], out[2], out[3] = byte(border>>16), byte(border>>8), byte(border), 255
					}
				}
			}
		}
	})
	return v.dst
}

// DrawStyle is shared between the collection, the graphics picker and previews.
func DrawStyle(c paint.Canvas, id string, x, y, width float64, p Pose, style, quality int, dark bool) {
	if Human(id) {
		Draw(c, id, x, y, width, p)
		return
	}
	w := max(2, int(math.Round(width*c.Scale))) &^ 1
	v := NewPair(id, w, style, quality, dark, nil)
	im := v.Frame(p)
	pos := image.Pt(c.X(x)-w/2, c.Y(y)-w/4)
	draw.Draw(c.RGBA, im.Bounds().Add(pos), im, image.Point{}, draw.Over)
}
