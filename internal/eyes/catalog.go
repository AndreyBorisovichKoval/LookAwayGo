// Package eyes owns the stable identifiers and all original eye artwork.
package eyes

import (
	"image"
	"math"

	"lookawaygo/internal/paint"
)

const Auto = "auto"

type Style struct {
	ID, Name string
	Tint     int
}

var Catalog = []Style{
	{"lagoon", "Лагуна", 0xd5f5ee},
	{"lynx", "Рысь", 0xffe9c5},
	{"pulse", "Пульс", 0xdce9ff},
	{"aster", "Астра", 0xf1e4ff},
	{"panda", "Панда", 0xe7edfa},
	{"riviera", "Ривьера", 0xffe0dc},
	{"owl", "Филин", 0xffefd5},
	{"pixel", "Пиксель", 0xd3f4fa},
	{"matcha", "Матча", 0xe2f4ce},
	{"ink", "Тушь", 0xffe5ef},
	{"mocha", "Мокко", 0xf7e5d7},
	{"cosmos", "Космос", 0xdee0ff},
	{"aurora", "Аврора", 0xffe5d7},
	{"atlas", "Атлас", 0xd2eafb},
}

func Find(id string) (Style, bool) {
	for _, s := range Catalog {
		if s.ID == id {
			return s, true
		}
	}
	return Style{}, false
}

func IDs() []string {
	out := make([]string, 0, len(Catalog))
	for _, s := range Catalog {
		out = append(out, s.ID)
	}
	return out
}

type Pose struct {
	Open, LookX, LookY float64
}

// At maps progress to a fast closing stroke, a short hold and a slower opening.
// A small glance happens between blinks, not at the instant of closure.
func At(id string, progress float64, count int) Pose { return AtSpeed(id, progress, count, 100) }
func AtSpeed(id string, progress float64, count, speed int) Pose {
	phase := math.Mod(max(0, progress)*float64(count), 1)
	ease := func(v float64) float64 { v = max(0, min(v, 1)); return v * v * (3 - 2*v) }
	phase = .44 + (phase-.44)*float64(speed)/100
	open := 1 - ease((phase-.32)/.105) + ease((phase-.49)/.18)
	k := 0
	for i, s := range Catalog {
		if id == s.ID {
			k = i
			break
		}
	}
	amp := []float64{4, 3, 2, 3, 3, 4, 2, 3, 2, 1, 3, 2, 1.7, 1.4}[k]
	shift := math.Sin(progress*2*math.Pi + float64(k)*.9)
	return Pose{open, amp * shift, 1.5 * math.Sin(progress*4*math.Pi)}
}

// Quintic easing joins the stationary open and closed poses with zero
// velocity and acceleration.
func settle(t float64) float64 {
	t = max(0., min(1., t))
	return t * t * t * (10 + t*(6*t-15))
}

// Timed keeps closure perceptible even for a one-second reminder, without
// stretching a single blink across the full length of a long reminder.
func Timed(id string, progress float64, count, speed int, seconds float64) Pose {
	cycle := seconds / float64(count)
	phase := math.Mod(progress*float64(count), 1) * cycle
	length := min(cycle*.78, .52*100/float64(speed))
	hold := max(.105, length*.22)
	closeFor := (length - hold) * .37
	start := cycle*.46 - closeFor - hold*.5
	// Most of the glance happens behind the lids. A small drift remains
	// during fixation, with no discontinuity between successive blinks.
	turn := math.Floor(progress*float64(count)) + settle((phase-start)/length)
	p := AtSpeed(id, .22*progress+.78*turn/float64(count), count, speed)
	p.Open = 1 - settle((phase-start)/closeFor) + settle((phase-start-closeFor-hold)/(length-hold-closeFor))
	return p
}

// Draw uses a 240 × 120 view box. The right eye mirrors the left, with
// a common gaze and light source in screen coordinates.
func Draw(c paint.Canvas, id string, x, y, width float64, p Pose) {
	if Human(id) {
		drawHuman(c, id, x, y, width, p)
		return
	}
	c = c.Local(x, y, width/240, 1)
	if id == "pulse" {
		visor(c)
	}
	if id == "riviera" {
		c.Fill(paint.M(-18, -9).Q(0, -20, 18, -9).L(17, 0).Q(0, -11, -17, 0), 0x8b2242)
		c.Fill(paint.M(-18, -12).Q(0, -23, 18, -12).L(17, -4).Q(0, -15, -17, -4), 0xfa5160)
	}
	for _, dir := range []float64{1, -1} {
		e := eye{c.Local(-49*dir, 0, 1, dir), p.Open, p.LookX * dir, p.LookY, dir, nil}
		e.draw(id)
	}
	if id == "owl" {
		c.Gradient(paint.M(-9, 11).Q(0, 5, 9, 11).Q(7, 18, 0, 23).Q(-7, 18, -9, 11), 0xffbc42, 0xec782a)
	}
}
func Image(id string, width int, p Pose) *image.RGBA {
	c := paint.New(width, width/2, 1)
	Draw(c, id, float64(width)/2, float64(width)/4, float64(width), p)
	return c.RGBA
}
