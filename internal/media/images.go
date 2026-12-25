package media

import (
	"bytes"
	"errors"
	"image"
	"image/draw"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/webp"
)

var ErrImage = errors.New("GIF / PNG / WebP · ≤ 1024 × 1024, 200 frames, 12 MP total")

type Animation struct {
	frames []*image.RGBA
	ends   []int
	total  int
}

func valid(w, h, n int) bool {
	return w > 0 && h > 0 && w <= 1024 && h <= 1024 && n <= 200 && w*h*n <= 12000000
}
func (a *Animation) add(src image.Image, ms int) error {
	r := src.Bounds()
	if !valid(r.Dx(), r.Dy(), len(a.frames)+1) {
		return ErrImage
	}
	im := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(im, im.Bounds(), src, r.Min, draw.Src)
	a.frames = append(a.frames, im)
	a.total += max(25, ms)
	a.ends = append(a.ends, a.total)
	return nil
}
func (a *Animation) Draw(dst *image.RGBA, ms int) {
	n := 0
	ms %= a.total
	for a.ends[n] <= ms {
		n++
	}
	im := a.frames[n]
	w, h := im.Bounds().Dx(), im.Bounds().Dy()
	s := min(float64(dst.Bounds().Dx())/float64(w), float64(dst.Bounds().Dy())/float64(h))
	w, h = max(1, int(float64(w)*s)), max(1, int(float64(h)*s))
	pos := dst.Bounds().Size().Sub(image.Pt(w, h)).Div(2)
	xdraw.ApproxBiLinear.Scale(dst, image.Rect(0, 0, w, h).Add(pos), im, im.Bounds(), draw.Over, nil)
}
func (a *Animation) png(path string) error {
	b, err := read(path, 8<<20)
	if err != nil {
		return err
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(b))
	if err != nil || !valid(cfg.Width, cfg.Height, len(a.frames)+1) {
		return ErrImage
	}
	if len(a.frames) > 0 && a.frames[0].Bounds().Size() != image.Pt(cfg.Width, cfg.Height) {
		return ErrImage
	}
	im, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return err
	}
	return a.add(im, 65)
}

// Bound the number of image descriptors before calling gif.DecodeAll.
func gifWithinLimit(data []byte) bool {
	if len(data) < 13 {
		return false
	}
	w, h := int(le.Uint16(data[6:])), int(le.Uint16(data[8:]))
	skip := func(v byte) int {
		if v&128 != 0 {
			return 6 << uint(v&7)
		}
		return 0
	}
	i, n := 13+skip(data[10]), 0
	for i < len(data) {
		switch data[i] {
		case 0x3b:
			return n > 0
		case 0x21:
			i += 2
		case 0x2c:
			if i+10 >= len(data) {
				return false
			}
			n++
			if !valid(w, h, n) {
				return false
			}
			i += 11 + skip(data[i+9])
		default:
			return false
		}
		for i < len(data) {
			l := int(data[i])
			i += 1 + l
			if l == 0 {
				break
			}
		}
	}
	return false
}
func (a *Animation) gif(b []byte) error {
	if !gifWithinLimit(b) {
		return ErrImage
	}
	g, err := gif.DecodeAll(bytes.NewReader(b))
	if err != nil {
		return err
	}
	canvas := image.NewRGBA(image.Rect(0, 0, g.Config.Width, g.Config.Height))
	for i, frame := range g.Image {
		last := bytes.Clone(canvas.Pix)
		draw.Draw(canvas, frame.Bounds(), frame, frame.Bounds().Min, draw.Over)
		if err := a.add(canvas, g.Delay[i]*10); err != nil {
			return err
		}
		switch g.Disposal[i] {
		case gif.DisposalBackground:
			draw.Draw(canvas, frame.Bounds(), image.Transparent, image.Point{}, draw.Src)
		case gif.DisposalPrevious:
			copy(canvas.Pix, last)
		}
	}
	return nil
}
func u24(b []byte) int { return int(b[0]) | int(b[1])<<8 | int(b[2])<<16 }
func (a *Animation) webp(b []byte) error {
	if len(b) < 20 || string(b[8:12]) != "WEBP" {
		return ErrImage
	}
	var canvas *image.RGBA
	for pos := 12; pos+8 <= len(b); {
		size := int(le.Uint32(b[pos+4:]))
		if pos+8+size > len(b) {
			return ErrImage
		}
		v := b[pos+8 : pos+8+size]
		switch string(b[pos : pos+4]) {
		case "VP8X":
			if len(v) != 10 {
				return ErrImage
			}
			w, h := u24(v[4:])+1, u24(v[7:])+1
			if !valid(w, h, 1) {
				return ErrImage
			}
			canvas = image.NewRGBA(image.Rect(0, 0, w, h))
		case "ANMF":
			if canvas == nil || len(v) < 24 {
				return ErrImage
			}
			x, y, w, h := 2*u24(v), 2*u24(v[3:]), u24(v[6:])+1, u24(v[9:])+1
			r := image.Rect(x, y, x+w, y+h)
			if !r.In(canvas.Bounds()) {
				return ErrImage
			}
			frame := append([]byte("RIFF    WEBP"), v[16:]...)
			if string(v[16:20]) == "ALPH" {
				frame = append([]byte("RIFF    WEBPVP8X\x0a\x00\x00\x00\x10\x00\x00\x00"), v[6:12]...)
				frame = append(frame, v[16:]...)
			}
			le.PutUint32(frame[4:], uint32(len(frame)-8))
			cfg, err := webp.DecodeConfig(bytes.NewReader(frame))
			if err != nil || cfg.Width != w || cfg.Height != h {
				return ErrImage
			}
			im, err := webp.Decode(bytes.NewReader(frame))
			if err != nil {
				return err
			}
			op := draw.Over
			if v[15]&2 != 0 {
				op = draw.Src
			}
			draw.Draw(canvas, r, im, image.Point{}, op)
			if err = a.add(canvas, u24(v[12:])); err != nil {
				return err
			}
			if v[15]&1 != 0 {
				draw.Draw(canvas, r, image.Transparent, image.Point{}, draw.Src)
			}
		}
		pos += 8 + size + size%2
	}
	if len(a.frames) > 0 {
		return nil
	}
	cfg, err := webp.DecodeConfig(bytes.NewReader(b))
	if err != nil || !valid(cfg.Width, cfg.Height, 1) {
		return ErrImage
	}
	im, err := webp.Decode(bytes.NewReader(b))
	if err != nil {
		return err
	}
	return a.add(im, 1000)
}
func Load(path string) (*Animation, error) {
	if !local(path) {
		return nil, ErrImage
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	a := &Animation{}
	if info.IsDir() {
		entries, err := os.ReadDir(path)
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if entry.Type().IsRegular() && strings.EqualFold(filepath.Ext(entry.Name()), ".png") {
				if err = a.png(filepath.Join(path, entry.Name())); err != nil {
					return nil, err
				}
			}
		}
	} else if strings.EqualFold(filepath.Ext(path), ".png") {
		err = a.png(path)
	} else {
		var b []byte
		b, err = read(path, 12<<20)
		if err != nil {
			return nil, err
		}
		if strings.EqualFold(filepath.Ext(path), ".gif") {
			err = a.gif(b)
		} else {
			err = a.webp(b)
		}
	}
	if err != nil {
		return nil, err
	}
	if a.total == 0 {
		return nil, ErrImage
	}
	return a, nil
}
