package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"lookawaygo/internal/eyes"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"time"
)

type Kind int

const (
	Blink Kind = iota
	Far
	Walk
)

type Timer struct {
	Disabled bool   `json:"disabled,omitempty"`
	Until    string `json:"off_until,omitempty"`
	Level    int    `json:"level"`
	Counting int    `json:"counting,omitempty"`
	Minutes  int    `json:"interval_minutes,omitempty"`
	EverySec int    `json:"interval_seconds,omitempty"`
	Seconds  int    `json:"duration_seconds"`
}

func (t Timer) Interval() time.Duration {
	return time.Duration(t.Minutes)*time.Minute + time.Duration(t.EverySec)*time.Second
}
func (t Timer) Duration() time.Duration { return time.Duration(t.Seconds) * time.Second }

type Settings struct {
	Options
	Version      int      `json:"version"`
	Style        string   `json:"style"`
	Excluded     []string `json:"excluded,omitempty"`
	Timers       [3]Timer `json:"timers"`
	Snooze       int      `json:"snooze_minutes"`
	Count        int      `json:"blinks"`
	Size         int      `json:"eye_width_px"`
	WidthPercent int      `json:"eye_width_percent"`
	CustomBlink  bool     `json:"custom_blink,omitempty"`
	Sound        bool     `json:"end_sound"`
}

func Defaults() Settings {
	return Settings{Version: 2, Style: eyes.Auto, Timers: [3]Timer{
		{EverySec: 30, Seconds: 3}, {Minutes: 20, Seconds: 20, Level: 1}, {Minutes: 30, Seconds: 300, Level: 2},
	}, Snooze: 5, Count: 2, Size: 1440, WidthPercent: 75, Sound: true, Options: DefaultOptions()}
}

func (s Settings) Pool() []string {
	ids := eyes.IDs()
	return slices.DeleteFunc(ids, func(id string) bool { return slices.Contains(s.Excluded, id) })
}

func (s Settings) Validate() error {
	if s.Version != 2 {
		return errors.New(s.Tr("неизвестная версия настроек", "Unknown settings version"))
	}
	if _, ok := eyes.Find(s.Style); s.Style != eyes.Auto && !ok {
		return errors.New(s.Tr("неизвестный стиль", "Unknown eye style"))
	}
	if len(s.Pool()) == 0 {
		return errors.New(s.Tr("оставьте хотя бы одну пару в режиме «Авто»", "Keep at least one pair in Auto mode"))
	}
	if s.Snooze < 1 || s.Snooze > 240 || s.Size < 120 || s.Size > 3840 || (s.WidthPercent != 0 && (s.WidthPercent < 15 || s.WidthPercent > 90)) || s.Count < 1 || s.Count > 5 {
		return errors.New(s.Tr("проверьте настройки отсрочки и моргания", "Check snooze and blink settings"))
	}
	if err := s.Options.validate(); err != nil {
		return err
	}
	for k, t := range s.Timers {
		limits := Limits(Kind(k))
		interval := t.Minutes
		if k == int(Blink) {
			interval = t.EverySec
			if t.Minutes != 0 || t.Seconds < s.Count || t.Seconds >= interval || s.NoticeBlink > interval/2 {
				return errors.New(s.Tr("проверьте длительность, число морганий и предупреждение", "Check duration, blink count and advance notice"))
			}
		} else if t.EverySec != 0 {
			return errors.New(s.Tr("для этого таймера задайте интервал в минутах", "Set this interval in minutes"))
		}
		if !t.common() || !limits.Interval.Has(interval) || !limits.Duration.Has(t.Seconds) {
			return fmt.Errorf(s.Tr("%s — интервал %d–%d, длительность %d–%d с", "%s — interval %d–%d, duration %d–%d s"), s.Label(Kind(k)), limits.Interval.Min, limits.Interval.Max, limits.Duration.Min, limits.Duration.Max)
		}

	}
	return nil
}

// Bag is persisted separately from shareable preferences. Pool is canonical,
// Left is a shuffled suffix. A changed selection begins a fresh round.
type Bag struct {
	Pool []string `json:"pool"`
	Left []string `json:"left"`
	Last string   `json:"last"`
}

func (b Bag) valid(pool []string) bool {
	if !slices.Equal(b.Pool, pool) || len(b.Left) == 0 || len(b.Left) >= len(pool) || !slices.Contains(pool, b.Last) {
		return false
	}
	seen := map[string]bool{b.Last: true}
	for _, id := range b.Left {
		if !slices.Contains(pool, id) || seen[id] {
			return false
		}
		seen[id] = true
	}
	return true
}

// Next is pure with respect to the previous bag. Commit the returned bag
// only after a real reminder has appeared, once for the whole desktop.
func (b Bag) Next(s Settings) (string, Bag) {
	if s.Style != eyes.Auto {
		return s.Style, b
	}
	return b.Pick(s.Pool())
}
func (b Bag) Pick(pool []string) (string, Bag) {
	if len(pool) == 0 {
		return "", b
	}
	if !b.valid(pool) {
		b.Pool = pool
		b.Left = slices.Clone(pool)
		rand.Shuffle(len(pool), func(i, j int) { b.Left[i], b.Left[j] = b.Left[j], b.Left[i] })
		if len(pool) > 1 && b.Left[0] == b.Last {
			j := 1 + rand.IntN(len(pool)-1)
			b.Left[0], b.Left[j] = b.Left[j], b.Left[0]
		}
	}
	b.Last, b.Left = b.Left[0], b.Left[1:]
	return b.Last, b
}

func Read(path string, v any) error {
	d, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err = json.Unmarshal(d, v); err != nil {
		return fmt.Errorf("%s — %w", path, err)
	}
	return nil
}
func Save(path string, v any) error {
	d, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".lookaway-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(append(d, '\n'))
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
