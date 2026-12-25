package desktop

import (
	"image"
	"runtime"
	"sync"

	"lookawaygo/internal/eyes"
	"lookawaygo/internal/paint"
	"lookawaygo/internal/ui"
)

// Pixel centers map to premultiplied source samples. Neighbor indices are
// replicated at both ends. All weights use eight fractional bits.
type tap struct {
	i, j, left, right int
	w, inner, extra   uint64
}

func sampleAt(n, src, dst int) tap {
	v := max(0, min((src-1)*256, ((2*n+1)*src*128/dst)-128))
	i := v / 256
	t := float64(v%256) / 256
	s := .5 * t * (1 - t)
	return tap{i, min(i+1, src-1), max(i-1, 0), min(i+2, src-1), uint64(v % 256),
		uint64(256*t*(.5+t*(2-1.5*t))/(1+s) + .5), uint64(256*s + .5)}
}

// Catmull-Rom weights are -(1-t)s, (1-u)(1+s), u(1+s), -ts.
// Interpolate each pair in parallel, then apply the small correction
// only on opaque skin. The transparent halo uses ordinary linear coverage.
func (t *tap) cubic(a, b, c, d uint64) uint64 {
	if (a&b&c&d)>>48 != 255 || t.extra == 0 {
		return paint.Lerp(b, c, t.w)
	}
	mid, outer := paint.Lerp(b, c, t.inner), paint.Lerp(a, d, t.w)
	// Keep each lane unsigned during the subtraction. Adding 256
	// contributes exactly extra units after rounding and shifting back.
	const ones = 0x0001000100010001
	correction := (((mid+256*ones-outer)*t.extra + 128*ones) >> 8) & (255 * ones)
	// With a bias of 512 the range is [480,799]. Bit 9 rejects
	// negative values, bit 8 saturates values above 255.
	val := mid + ones*(512-t.extra) + correction
	nonnegative := ((val >> 9) & ones) * 255
	overflow := ((val >> 8) & ones) * 255
	return (val | overflow) & nonnegative
}

// Scratch is owned by one overlay. The same portrait frame is reused
// in place by ui.Renderer for the lifetime of that reminder.
type resizeCache struct {
	w, h, workers int
	xs, ys        []tap
	lines         []uint64
	source        *image.RGBA
	tone          *ui.ToneTable
	pose          eyes.Pose
	sharp         bool
}

func (d *dib) scale(im *image.RGBA) { d.scaleWithTone(im, nil) }
func (d *dib) scaleWithTone(im *image.RGBA, tone *ui.ToneTable) {
	d.resize.source = nil
	d.scaleRows(im, tone, 0, d.h, false)
}

func (d *dib) scalePortrait(im *image.RGBA, tone *ui.ToneTable, pose eyes.Pose, sharp bool) {
	r := &d.resize
	sharp = sharp && d.w > im.Rect.Dx()
	y0, y1 := 0, d.h
	if r.source == im && r.tone == tone && r.sharp == sharp {
		if pose.SamePortrait(r.pose) {
			return
		}
		// Include the full support of the reconstruction filter.
		a, b := eyes.PortraitRows(r.pose.Open == 1 && pose.Open == 1)
		y0 = max(0, (a-3)*d.h/im.Rect.Dy())
		y1 = min(d.h, (b+3)*d.h/im.Rect.Dy()+1)
	}
	d.scaleRows(im, tone, y0, y1, sharp)
	r.source, r.tone, r.pose, r.sharp = im, tone, pose, sharp
}

func (d *dib) scaleRows(im *image.RGBA, tone *ui.ToneTable, y0, y1 int, sharp bool) {
	w, h := im.Rect.Dx(), im.Rect.Dy()
	if w == d.w && h == d.h {
		d.copyWithTone(im, tone)
		return
	}
	r := &d.resize
	if r.w != w || r.h != h {
		r.w, r.h = w, h
		r.workers = min(6, runtime.GOMAXPROCS(0), 1+d.w*d.h/200000)
		r.lines = make([]uint64, w*r.workers)
		r.xs, r.ys = make([]tap, d.w), make([]tap, d.h)
		for x := range r.xs {
			r.xs[x] = sampleAt(x, w, d.w)
		}
		for y := range r.ys {
			r.ys[y] = sampleAt(y, h, d.h)
		}
	}
	render := func(worker int) {
		line := r.lines[worker*w:][:w]
		start, end := y0+(y1-y0)*worker/r.workers, y0+(y1-y0)*(worker+1)/r.workers
		for y := start; y < end; y++ {
			t := r.ys[y]
			a, b := im.Pix[t.i*im.Stride:], im.Pix[t.j*im.Stride:]
			if sharp {
				prev, next := im.Pix[t.left*im.Stride:], im.Pix[t.right*im.Stride:]
				for x := range line {
					line[x] = t.cubic(paint.Wide(prev[4*x:]), paint.Wide(a[4*x:]), paint.Wide(b[4*x:]), paint.Wide(next[4*x:]))
				}
			} else {
				for x := range line {
					line[x] = paint.Lerp(paint.Wide(a[4*x:]), paint.Wide(b[4*x:]), t.w)
				}
			}
			dst := d.pix[y*d.w*4:]
			for i := range r.xs {
				v := &r.xs[i]
				var c uint64
				if sharp {
					c = v.cubic(line[v.left], line[v.i], line[v.j], line[v.right])
				} else {
					c = paint.Lerp(line[v.i], line[v.j], v.w)
				}
				q := dst[i*4 : i*4+4]
				b, g, red, alpha := byte(c>>16), byte(c>>32), byte(c), byte(c>>48)
				if tone != nil {
					lut := &tone[alpha]
					b, g, red = lut[b], lut[g], lut[red]
				}
				q[0], q[1], q[2], q[3] = b, g, red, alpha
			}
		}
	}
	var wg sync.WaitGroup
	for n := 1; n < r.workers; n++ {
		wg.Add(1)
		go func() { defer wg.Done(); render(n) }()
	}
	render(0)
	wg.Wait()
}
