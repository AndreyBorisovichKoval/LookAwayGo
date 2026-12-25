// Package paint draws paths in logical coordinates, including on a transparent
// overlay. RGBA pixels stay premultiplied up to the Win32 boundary.
package paint

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"golang.org/x/image/vector"
)

type Canvas struct {
	*image.RGBA
	Scale  float64
	dx, dy float64
	flip   float64
}

func New(w, h int, scale float64) Canvas {
	return Canvas{image.NewRGBA(image.Rect(0, 0, w, h)), scale, 0, 0, 1}
}

func CanvasFor(im *image.RGBA, scale float64) Canvas { return Canvas{im, scale, 0, 0, 1} }

func (c Canvas) Local(x, y, scale, dir float64) Canvas {
	c.dx += x * c.Scale * c.flip
	c.dy += y * c.Scale
	c.Scale *= scale
	c.flip *= dir
	return c
}

func (c Canvas) X(x float64) int { return int(math.Round(c.dx + x*c.Scale*c.flip)) }
func (c Canvas) Y(y float64) int { return int(math.Round(c.dy + y*c.Scale)) }
func Color(v int) color.RGBA     { return color.RGBA{byte(v >> 16), byte(v >> 8), byte(v), 255} }
func Mix(a, b int, t float64) int {
	t = min(1, max(0, t))
	v := 0
	for i := 0; i <= 16; i += 8 {
		v |= int(float64((a>>i)&255)*(1-t)+float64((b>>i)&255)*t+.5) << i
	}
	return v
}
func (c Canvas) Clear(v int) {
	draw.Draw(c.RGBA, c.Bounds(), image.NewUniform(Color(v)), image.Point{}, draw.Src)
}

// Path commands are absolute in the current coordinate system.
type command struct {
	n  int
	xy [6]float64
}
type Path []command

func M(x, y float64) Path                { return Path{{2, [6]float64{x, y}}} }
func (p Path) L(x, y float64) Path       { return append(p, command{2, [6]float64{x, y}}) }
func (p Path) Q(x, y, a, b float64) Path { return append(p, command{4, [6]float64{x, y, a, b}}) }
func (p Path) C(x, y, a, b, u, v float64) Path {
	return append(p, command{6, [6]float64{x, y, a, b, u, v}})
}

func (c Canvas) raster(p Path) (*vector.Rasterizer, image.Rectangle) {
	x0, y0, x1, y1 := 1e9, 1e9, -1e9, -1e9
	for _, cmd := range p {
		for j := 0; j < cmd.n; j += 2 {
			x, y := c.dx+cmd.xy[j]*c.Scale*c.flip, c.dy+cmd.xy[j+1]*c.Scale
			x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
		}
	}
	r := image.Rect(int(math.Floor(x0)), int(math.Floor(y0)), int(math.Ceil(x1)), int(math.Ceil(y1))).Intersect(c.Bounds())
	if r.Empty() {
		return nil, r
	}
	z := vector.NewRasterizer(r.Dx(), r.Dy())
	for i, cmd := range p {
		var a [6]float32
		for j := 0; j < cmd.n; j += 2 {
			a[j] = float32(c.dx + cmd.xy[j]*c.Scale*c.flip - float64(r.Min.X))
			a[j+1] = float32(c.dy + cmd.xy[j+1]*c.Scale - float64(r.Min.Y))
		}
		switch {
		case i == 0:
			z.MoveTo(a[0], a[1])
		case cmd.n == 2:
			z.LineTo(a[0], a[1])
		case cmd.n == 4:
			z.QuadTo(a[0], a[1], a[2], a[3])
		default:
			z.CubeTo(a[0], a[1], a[2], a[3], a[4], a[5])
		}
	}
	z.ClosePath()
	return z, r
}

func (c Canvas) Fill(p Path, v int) {
	z, r := c.raster(p)
	if z != nil {
		z.Draw(c.RGBA, r, image.NewUniform(Color(v)), image.Point{})
	}
}

func (c Canvas) Gradient(p Path, top, bottom int) {
	z, r := c.raster(p)
	if z == nil {
		return
	}
	src := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	for y := 0; y < r.Dy(); y++ {
		col := Color(Mix(top, bottom, float64(y)/float64(r.Dy())))
		row := src.Pix[y*src.Stride : (y+1)*src.Stride]
		for x := 0; x < len(row); x += 4 {
			row[x], row[x+1], row[x+2], row[x+3] = col.R, col.G, col.B, 255
		}
	}
	mask := image.NewAlpha(src.Bounds())
	z.Draw(mask, mask.Bounds(), image.White, image.Point{})
	draw.DrawMask(c.RGBA, r, src, image.Point{}, mask, image.Point{}, draw.Over)
}

// Clip the iris and highlights to the moving eyelids.
func (c Canvas) Clip(p Path, fn func(Canvas)) {
	z, r := c.raster(p)
	if z == nil {
		return
	}
	mask := image.NewAlpha(image.Rect(0, 0, r.Dx(), r.Dy()))
	z.Draw(mask, mask.Bounds(), image.White, image.Point{})
	layer := c
	layer.RGBA = image.NewRGBA(mask.Bounds())
	layer.dx -= float64(r.Min.X)
	layer.dy -= float64(r.Min.Y)
	fn(layer)
	draw.DrawMask(c.RGBA, r, layer.RGBA, image.Point{}, mask, image.Point{}, draw.Over)
}

func Oval(x, y, w, h float64) Path {
	const k = .552284749831
	a, b := w*k, h*k
	return M(x+w, y).C(x+w, y+b, x+a, y+h, x, y+h).C(x-a, y+h, x-w, y+b, x-w, y).C(x-w, y-b, x-a, y-h, x, y-h).C(x+a, y-h, x+w, y-b, x+w, y)
}
func Box(x, y, w, h, r float64) Path {
	r = min(r, w/2, h/2)
	return M(x+r, y).L(x+w-r, y).Q(x+w, y, x+w, y+r).L(x+w, y+h-r).Q(x+w, y+h, x+w-r, y+h).L(x+r, y+h).Q(x, y+h, x, y+h-r).L(x, y+r).Q(x, y, x+r, y)
}
func (c Canvas) Dot(x, y, r float64, col int) { c.Fill(Oval(x, y, r, r), col) }
func (c Canvas) Rect(x, y, w, h, r float64, col int) {
	if r == 0 {
		draw.Draw(c.RGBA, image.Rect(c.X(x), c.Y(y), c.X(x+w), c.Y(y+h)), image.NewUniform(Color(col)), image.Point{}, draw.Src)
		return
	}
	c.Fill(Box(x, y, w, h, r), col)
}
func (c Canvas) Line(x, y, u, v, t float64, col int) {
	a := math.Atan2(v-y, u-x)
	dx, dy := t/2*math.Sin(a), t/2*math.Cos(a)
	c.Fill(M(x+dx, y-dy).L(u+dx, v-dy).L(u-dx, v+dy).L(x-dx, y+dy), col)
	c.Dot(x, y, t/2, col)
	c.Dot(u, v, t/2, col)
}
func (c Canvas) Star(x, y, r float64, col int) {
	a := r * .15
	c.Fill(M(x, y-r).Q(x+a, y-a, x+r, y).Q(x+a, y+a, x, y+r).Q(x-a, y+a, x-r, y).Q(x-a, y-a, x, y-r), col)
}
