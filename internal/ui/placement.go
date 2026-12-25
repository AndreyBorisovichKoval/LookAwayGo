package ui

import "image"

func (s Screen) Place(r image.Rectangle, position, x, y int, cursor image.Point) image.Rectangle {
	free := s.Work.Size().Sub(r.Size())
	if position >= 0 && position <= 8 {
		x = position % 3 * 50
		y = position / 3 * 50
	}
	p := s.Work.Min.Add(image.Pt(free.X*x/100, free.Y*y/100))
	if position == 9 {
		p = cursor.Add(image.Pt(26, 24))
		if !cursor.In(s.Work) {
			p = r.Min
		}
		if p.X+r.Dx() > s.Work.Max.X {
			p.X = cursor.X - r.Dx() - 26
		}
		if p.Y+r.Dy() > s.Work.Max.Y {
			p.Y = cursor.Y - r.Dy() - 24
		}
	}
	p.X = max(s.Work.Min.X, min(p.X, s.Work.Max.X-r.Dx()))
	p.Y = max(s.Work.Min.Y, min(p.Y, s.Work.Max.Y-r.Dy()))
	return image.Rectangle{Min: p, Max: p.Add(r.Size())}
}
func (s Screen) Panel(scale int) (image.Rectangle, bool) {
	ratio := float64(max(100, scale)) / 100
	screen := s
	screen.DPI = int(s.Scale() * 96 * ratio)
	return screen.Window()
}
