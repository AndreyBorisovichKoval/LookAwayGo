package core

import (
	"encoding/json"
	"testing"
)

func TestGraphicsSettings(t *testing.T) {
	s := Defaults()
	if s.Graphics != 0 || s.Quality != 0 {
		t.Fatal("defaults")
	}
	for i := -1; i < 4; i++ {
		for j := -1; j < 5; j++ {
			s.Graphics, s.Quality = i, j
			valid := i >= 0 && i <= 2 && j >= 0 && j <= 3
			if (s.Validate() == nil) != valid {
				t.Fatal(i, j)
			}
			if !valid {
				continue
			}
			for _, p := range []Settings{s.ProfileCopy(), s.Shared(), s.Preset(2)} {
				data, err := json.Marshal(p)
				var q Settings
				if err != nil || json.Unmarshal(data, &q) != nil || q.Graphics != i || q.Quality != j {
					t.Fatal(i, j)
				}
			}
		}
	}
}
