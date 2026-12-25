package core

import (
	"lookawaygo/internal/eyes"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestRoundsAcrossRestarts(t *testing.T) {
	s := Defaults()
	if s.Style != eyes.Auto || len(s.Pool()) != 14 || s.Validate() != nil {
		t.Fatal(s)
	}
	path := filepath.Join(t.TempDir(), "queue.json")
	var b Bag
	last := ""
	for round := 0; round < 5; round++ {
		seen := map[string]bool{}
		for range s.Pool() {
			id, next := b.Next(s)
			if seen[id] || id == last || !slices.Contains(s.Pool(), id) {
				t.Fatal(round, id)
			}
			last = id
			seen[id] = true
			if err := Save(path, next); err != nil {
				t.Fatal(err)
			}
			b = Bag{}
			if err := Read(path, &b); err != nil {
				t.Fatal(err)
			}
		}
	}
}
func TestSelection(t *testing.T) {
	s := Defaults()
	var b Bag
	first, b := b.Next(s)
	expected := b.Left[0]
	s.Style = first
	for range 5 {
		id, next := b.Next(s)
		if id != first || !slices.Equal(b.Left, next.Left) {
			t.Fatal("fixed mode consumed the bag")
		}
	}
	s.Style = eyes.Auto
	if id, _ := b.Next(s); id != expected {
		t.Fatal(id)
	}
	s.Excluded = eyes.IDs()[1:]
	for range 4 {
		id, next := b.Next(s)
		b = next
		if id != eyes.IDs()[0] {
			t.Fatal(id)
		}
	}
	s.Excluded = eyes.IDs()
	if s.Validate() == nil {
		t.Fatal("empty pool")
	}
}
func TestExample(t *testing.T) {
	var cfg Settings
	if err := Read(filepath.Join("..", "..", "examples", "config.example.json"), &cfg); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cfg, Defaults()) {
		t.Fatal("example config is out of date")
	}
}
func TestDamagedQueue(t *testing.T) {
	s := Defaults()
	b := Bag{Pool: s.Pool(), Last: "owl", Left: []string{"lagoon", "lagoon"}}
	got, next := b.Next(s)
	if got == b.Last || len(next.Left) != len(s.Pool())-1 || !next.valid(s.Pool()) {
		t.Fatal(next)
	}
}
func TestSchedule(t *testing.T) {
	now := time.Now()
	s := Defaults()
	var p Schedule
	p.Reset(now, s)
	p.Complete(Far, now.Add(20*time.Minute), s)
	when := now.Add(30 * time.Minute)
	if k, ok := p.Next(when); !ok || k != Walk {
		t.Fatal(k)
	}
	for range 3 {
		p.Snooze(Walk, when, s)
		if _, ok := p.Next(when); ok {
			t.Fatal("immediate reminder")
		}
		when = when.Add(5 * time.Minute)
		if k, ok := p.Next(when); !ok || k != Walk {
			t.Fatal(k)
		}
	}
	p.Complete(Walk, when, s)
	p.Pause(when, time.Hour)
	if _, ok := p.Next(when.Add(time.Hour)); ok {
		t.Fatal("burst after pause")
	}
	if k, ok := p.Next(when.Add(65 * time.Minute)); !ok || k != Blink {
		t.Fatal(k)
	}
}
