package eyes

import (
	"bytes"
	"testing"
)

func TestEveryStyleBlinks(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range Catalog {
		if s.ID == Auto || s.ID == "" || seen[s.ID] {
			t.Fatal(s.ID)
		}
		seen[s.ID] = true
		open, closed := Image(s.ID, 200, Pose{Open: 1}), Image(s.ID, 200, Pose{})
		if bytes.Equal(open.Pix, closed.Pix) {
			t.Fatal(s.Name)
		}
		count := 0
		wasClosed := false
		for i := range 1000 {
			shut := At(s.ID, float64(i)/1000, 5).Open < .05
			if shut && !wasClosed {
				count++
			}
			wasClosed = shut
		}
		if count != 5 {
			t.Fatal(s.Name, count)
		}
	}
}
