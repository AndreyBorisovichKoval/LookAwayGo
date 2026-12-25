package eyes

import (
	"embed"
	"image"
	"image/draw"
	"image/png"
	"math"
	"sync"

	xdraw "golang.org/x/image/draw"
	"lookawaygo/internal/paint"
)

//go:embed textures/*-hd*.png
var portraits embed.FS

// Each half of a texture is a separate exposure. Landmarks run from the
// temple toward the nose. The eyelid moves over the cornea, never scales it.
type landmarks struct {
	outer, inner, irisX, irisY, radius int
	upper, lower, lash                 [9]int
}
type portrait struct {
	once  sync.Once
	eyes  [2]landmarks
	skin  *image.RGBA
	atlas *image.RGBA
}

const portraitWidth, portraitHeight = 1774, 887

var humans = map[string]*portrait{
	"aurora": {eyes: [2]landmarks{
		{209, 663, 424, 476, 100, [9]int{506, 466, 438, 424, 425, 438, 469, 514, 554}, [9]int{506, 538, 557, 565, 567, 562, 555, 561, 554}, [9]int{555, 573, 583, 587, 584, 574, 563, 555, 555}},
		{1586, 1136, 1372, 476, 100, [9]int{508, 466, 438, 424, 425, 439, 468, 514, 554}, [9]int{508, 538, 557, 568, 568, 564, 555, 561, 554}, [9]int{558, 575, 586, 590, 585, 575, 564, 557, 557}},
	}},
	"atlas": {eyes: [2]landmarks{
		{218, 681, 436, 458, 96, [9]int{490, 451, 422, 405, 404, 418, 451, 492, 530}, [9]int{490, 510, 524, 533, 534, 527, 519, 526, 530}, [9]int{538, 552, 563, 566, 560, 548, 532, 524, 524}},
		{1573, 1128, 1380, 463, 96, [9]int{496, 455, 429, 412, 409, 421, 454, 493, 530}, [9]int{496, 520, 533, 539, 538, 533, 524, 531, 530}, [9]int{539, 558, 568, 571, 565, 550, 536, 527, 525}},
	}},
}

func Human(id string) bool { return humans[id] != nil }

func smooth(x float64) float64 {
	x = max(0., min(1., x))
	return x * x * (3 - 2*x)
}
func (h *portrait) load(id string) {
	bounds := image.Rect(0, 0, portraitWidth, portraitHeight)
	h.atlas = image.NewRGBA(image.Rect(0, 0, portraitWidth, portraitHeight*2))
	parallelLoad := func(suffix string, offset int) {
		data, err := portraits.Open("textures/" + id + "-hd" + suffix + ".png")
		if err != nil {
			panic(err)
		}
		defer data.Close()
		src, err := png.Decode(data)
		if err != nil {
			panic(err)
		}
		if src.Bounds() != bounds {
			panic("unexpected portrait size")
		}
		draw.Draw(h.atlas, bounds.Add(image.Pt(0, offset)), src, image.Point{}, draw.Src)
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { defer wg.Done(); parallelLoad("-closed", portraitHeight) }()
	parallelLoad("", 0)
	wg.Wait()
	// The iris is wholly inside the opaque part of the mask. Share the
	// first exposure and cap the slice so frame copies cannot see the second.
	h.skin = h.atlas.SubImage(bounds).(*image.RGBA)
	n := portraitHeight * h.skin.Stride
	h.skin.Pix = h.skin.Pix[:n:n]
	// Soft orbital edges, including the bridge of the nose. A smooth
	// alpha profile avoids any rectangular border on the user's desktop.
	for y := 0; y < portraitHeight; y++ {
		for x := 0; x < portraitWidth; x++ {
			u := math.Abs(float64(x)-portraitHeight) / portraitHeight
			v := (float64(y) - 430) / 430
			if v > 0 {
				v *= 1.14
			}
			d := u*u*u*u + v*v*v*v
			a := smooth((1 - d) / .62)
			if a >= 1 {
				continue
			}
			off := y*h.skin.Stride + x*4
			pixel := h.skin.Pix[off : off+4]
			for i, c := range pixel {
				pixel[i] = byte(float64(c)*a + .5)
			}
		}
	}
}
func curve(samples [9]int, u float64) float64 {
	t := max(0., min(8., u*8))
	i := min(7, int(t))
	f := t - float64(i)
	a, b, c, d := float64(samples[max(0, i-1)]), float64(samples[i]), float64(samples[i+1]), float64(samples[min(i+2, 8)])
	return b + .5*f*(c-a+f*(2*a-5*b+4*c-d+f*(3*(b-c)+d-a)))
}
func (h *portrait) frame(id string, p Pose) *image.RGBA {
	h.once.Do(func() { h.load(id) })
	if p.Open == 1 && p.LookX == 0 && p.LookY == 0 {
		return h.skin
	}
	dst := image.NewRGBA(h.skin.Bounds())
	DrawPortrait(dst, h.skin, id, p)
	return dst
}

// DrawPortrait draws into a reusable native buffer. Only the eye regions
// need new shading. The skin, transparent edge and halo stay immutable.
func DrawPortrait(dst, base *image.RGBA, id string, p Pose) {
	h := humans[id]
	h.once.Do(func() { h.load(id) })
	copy(dst.Pix, base.Pix)
	for side, eye := range h.eyes {
		amount := 1 - p.Open
		if side == 1 {
			amount -= .09 * amount * (1 - amount)
		}
		h.iris(dst, eye, p)
		if amount > 0 {
			h.lid(dst, eye, amount)
		}
	}
}

// A small coordinated saccade, pupil response and corneal light reflex.
// Only pixels inside the open palpebral fissure can move.
func (h *portrait) iris(dst *image.RGBA, e landmarks, p Pose) {
	if p.Open <= 0 || (p.LookX == 0 && p.LookY == 0) {
		return
	}
	dx, dy := p.LookX*3.4, p.LookY*2.4
	r := float64(e.radius)
	parallel(2*e.radius+41, 140000, func(x0, x1 int) {
		for x := e.irisX - e.radius - 20 + x0; x < e.irisX-e.radius-20+x1; x++ {
			u := float64(x-e.outer) / float64(e.inner-e.outer)
			a, b := int(curve(e.upper, u)), int(curve(e.lower, u))
			for y := a; y <= b; y++ {
				w := smooth(float64(min(y-a, b-y)) / 10)
				xx, yy := float64(x-e.irisX), float64(y-e.irisY)
				d2 := xx*xx + yy*yy
				w *= smooth((1.75 - d2/(r*r)) / .64)
				// The window reflected on the cornea moves less. Feather
				// around it spatially so bright pixels never toggle mid-glance.
				w *= .68 + .32*smooth((sq(.42*xx)+sq(yy+22)-445)/1150)
				if w == 0 {
					continue
				}
				pupil := .095 * (p.LookY / 3) * smooth((3600-d2)/2760)
				fx, fy := float64(x)-w*(dx+pupil*xx), float64(y)-w*(dy+pupil*yy)
				sx, sy := int(fx), int(fy)
				i := y*dst.Stride + x*4
				j := sy*h.atlas.Stride + sx*4
				wx, wy := uint64((fx-float64(sx))*256+.5), uint64((fy-float64(sy))*256+.5)
				c := paint.Bilinear(h.atlas.Pix[j:], h.atlas.Stride, wx, wy)
				dst.Pix[i], dst.Pix[i+1], dst.Pix[i+2] = byte(c), byte(c>>32), byte(c>>16)
			}
		}
	})
}

// Project the rotating lid around the eye. The upper lid covers most of the
// aperture. The lower lid rises slightly. Lash tips swing down at contact.
func (h *portrait) lid(dst *image.RGBA, e landmarks, t float64) {
	left, right := min(e.outer, e.inner)-112, max(e.outer, e.inner)+113
	parallel(right-left, 360000, func(x0, x1 int) {
		for x := left + x0; x < left+x1; x++ {
			u := float64(x-e.outer) / float64(e.inner-e.outer)
			upper, lower, seam := curve(e.upper, u), curve(e.lower, u), curve(e.lash, u)
			near := min(u, 1-u)
			side := smooth((near + .23) / .22)
			if u > 1 {
				side = smooth((1.12 - u) / .12)
			}
			// Let the upper rim follow the cornea before settling into the
			// closed pose. The lower lash fan joins it only near contact.
			travel := lower - upper
			tip := upper + (seam-upper)*t - .42*travel*t*(1-t)
			lash := smooth((t - .69) / .30)
			arrive := smooth(t * 5)
			shadow := .26 * 4 * t * (1 - t)
			inverse := 1 / (.20 + .80*t)
			offset := seam - tip + portraitHeight
			dy := int(offset)
			wy := uint64((offset-float64(dy))*256 + .5)
			start, end := int(upper)-120, int(lower)+167
			for y := start; y < end; y++ {
				delta := float64(y) - tip
				if delta >= 125 {
					break
				}
				blend := side * smooth(float64(y-start)/34) * smooth(float64(end-y)/50)
				if blend == 0 {
					continue
				}
				i := y*dst.Stride + x*4
				q := dst.Pix[i : i+4]
				cover := smooth((2.5 - delta) / 5)
				if delta > 0 {
					cover = max(cover, lash*smooth((125-delta)/30))
					// Filter the projected lashes along the direction of
					// motion. Compressed strands otherwise break into dots.
					if delta < 100 && lash < 1 {
						src := seam + delta*inverse
						if src < portraitHeight-1 {
							row := int(src)
							j := (row+portraitHeight)*h.atlas.Stride + x*4
							a, b := float64(h.atlas.Pix[j]), float64(h.atlas.Pix[j+h.atlas.Stride])
							red := a + (b-a)*(src-float64(row))
							density := smooth((143 - red) / 121)
							shade := shadow * smooth(1-delta/26)
							f := 1 - blend*arrive*(shade+(.85-shade)*density*(1-lash)*smooth((100-delta)/15))
							for c := range 3 {
								q[c] = byte(float64(q[c])*f + .5)
							}
						}
					}
				}
				alpha := blend * arrive * cover
				if alpha <= 0 {
					continue
				}
				j := (y+dy)*h.atlas.Stride + x*4
				lid := paint.Lerp(paint.Wide(h.atlas.Pix[j:]), paint.Wide(h.atlas.Pix[j+h.atlas.Stride:]), wy)
				// A thin shadow follows the roots and vanishes at rest.
				shade := (1 - .38*(1-t)*smooth((delta+10)/10)) * float64(q[3]) / 255
				for c, shift := range [3]uint{0, 32, 16} {
					old := float64(q[c])
					q[c] = byte(old + (float64(byte(lid>>shift))*shade-old)*alpha + .5)
				}
			}
		}
	})
}

// SamePortrait lets both the renderer and the scaler reuse the frame
// during a blink hold. The gaze is completely hidden by closed eyelids.
func (p Pose) SamePortrait(prev Pose) bool {
	return p == prev || (p.Open == 0 && prev.Open == 0)
}

// PortraitRows gives the native rows that can change between frames.
// The guard bands include the extrema of the interpolated lid curves.
func PortraitRows(irisOnly bool) (int, int) {
	if irisOnly {
		return 380, 590
	}
	return 260, 760
}

// PortraitFrame allows a native compositor to sample the original exposure
// directly. Its pixels are immutable to callers.
func PortraitFrame(id string, p Pose) *image.RGBA { return humans[id].frame(id, p) }
func drawHuman(c paint.Canvas, id string, x, y, width float64, p Pose) {
	src := humans[id].frame(id, p)
	r := image.Rect(c.X(x-width/2), c.Y(y-width/4), c.X(x+width/2), c.Y(y+width/4))
	if r.Dx() < src.Rect.Dx()/3 {
		// Filter out skin frequencies above the gallery's pixel resolution.
		small := image.NewRGBA(image.Rect(0, 0, src.Rect.Dx()/4, src.Rect.Dy()/4))
		for y := range small.Rect.Dy() {
			for x := range small.Rect.Dx() {
				var sum [4]int
				for j := range 4 {
					row := src.Pix[(4*y+j)*src.Stride+16*x:]
					for i := range 16 {
						sum[i%4] += int(row[i])
					}
				}
				for i, v := range sum {
					small.Pix[y*small.Stride+x*4+i] = byte((v + 8) / 16)
				}
			}
		}
		src = small
	}
	xdraw.ApproxBiLinear.Scale(c.RGBA, r, src, src.Bounds(), draw.Over, nil)
}
