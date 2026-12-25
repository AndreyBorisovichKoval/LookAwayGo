package eyes

import (
	"bytes"
	"testing"
)

func TestPortraitMotion(t *testing.T) {
	for id := range humans {
		open := PortraitFrame(id, Pose{Open: 1})
		shifted := PortraitFrame(id, Pose{Open: 1, LookX: 3, LookY: 1})
		if bytes.Equal(open.Pix, shifted.Pix) {
			t.Fatal(id, "no movement")
		}
		for i := 0; i <= 10; i++ {
			im := PortraitFrame(id, Pose{Open: float64(i) / 10, LookX: -2})
			if im.RGBAAt(0, 0).A != 0 || im.RGBAAt(300, 320).A != 255 {
				t.Fatal(id, i)
			}
			for k := 0; k < len(im.Pix); k += 4 {
				if max(im.Pix[k], im.Pix[k+1], im.Pix[k+2]) > im.Pix[k+3] {
					t.Fatal(id, i, k)
				}
			}
		}
	}
}
func TestPerceptibleBlinks(t *testing.T) {
	for _, speed := range []int{50, 100, 200} {
		for count := 1; count <= 5; count++ {
			for duration := count; duration <= 10; duration++ {
				shut := false
				n := 0
				for ms := 0; ms < duration*1000; ms += 70 {
					closed := Timed("aurora", float64(ms)/float64(duration*1000), count, speed, float64(duration)).Open < .01
					if closed && !shut {
						n++
					}
					shut = closed
				}
				if n != count {
					t.Fatal(speed, count, duration, n)
				}
			}
		}
	}
}
