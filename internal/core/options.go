package core

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const Version = "1.0.0"
const ReleaseDate = "25.12.2026"
const MaxTimers = 15
const (
	Allow = iota
	Gentle
	Hold
	Freeze
	Chime
)

type Extra struct {
	Name string `json:"name"`
	Timer
}
type Rule struct {
	App    string `json:"process"`
	Policy int    `json:"policy"`
}

type Options struct {
	Graphics   int    `json:"graphics_style"`
	Quality    int    `json:"graphics_quality"`
	Locale     string `json:"language,omitempty"`
	Tajik      bool   `json:"tajik,omitempty"`
	FarView    int    `json:"distance_view"`
	WalkView   int    `json:"walk_view"`
	LoopScenes bool   `json:"loop_scenes"`
	Quick      []int  `json:"snooze_choices"`
	Hours      bool   `json:"hours_enabled,omitempty"`
	Days       int    `json:"weekday_mask"`
	Shift
	Week          map[int]Shift `json:"weekday_shifts,omitempty"`
	Limit         int           `json:"daily_minutes,omitempty"`
	ReadMode      bool          `json:"reading,omitempty"`
	Quiet         bool          `json:"silent,omitempty"`
	NoticeBlink   int           `json:"blink_warning_seconds,omitempty"`
	Off           bool          `json:"off,omitempty"`
	OffUntil      string        `json:"off_until,omitempty"`
	EN            bool          `json:"english,omitempty"`
	Theme         int           `json:"theme"`
	Scale         int           `json:"scale"`
	Warning       int           `json:"warning_seconds"`
	Merge         int           `json:"merge_seconds"`
	Idle          int           `json:"idle_minutes"`
	ResetIdle     int           `json:"reset_after_minutes"`
	Watch         bool          `json:"watch_activity,omitempty"`
	Grace         int           `json:"input_tolerance_seconds"`
	Confirm       bool          `json:"confirm_walk,omitempty"`
	Dim           int           `json:"dim_percent"`
	Position      int           `json:"position"`
	DisplayNumber int           `json:"display_number,omitempty"`
	Monitor       int           `json:"monitor"`
	X             int           `json:"x_percent"`
	Y             int           `json:"y_percent"`
	Alpha         int           `json:"opacity"`
	EyeMode       int           `json:"eye_mode"`
	SoftAuto      bool          `json:"soft_auto"`
	AutoOpacity   bool          `json:"auto_opacity"`
	NightEyes     bool          `json:"night_eyes"`
	NightFrom     int           `json:"night_from"`
	NightTo       int           `json:"night_to"`
	Speed         int           `json:"speed"`
	Reduced       bool          `json:"reduced_motion,omitempty"`
	Follow        bool          `json:"follow_cursor,omitempty"`
	Caption       bool          `json:"caption,omitempty"`
	Fullscreen    int           `json:"full_screen"`
	Meeting       int           `json:"presentation"`
	Rules         []Rule        `json:"rules,omitempty"`
	Stats         bool          `json:"statistics,omitempty"`
	Volume        int           `json:"volume"`
	StartSound    bool          `json:"start_sound,omitempty"`
	BlinkSound    bool          `json:"blink_sound,omitempty"`
	Melody        int           `json:"melody"`
	CustomSound   string        `json:"custom_sound,omitempty"`
	Animation     string        `json:"animation,omitempty"`
	Name          string        `json:"display_name,omitempty"`
	Tone          int           `json:"tone"`
	Phrases       [3][]string   `json:"phrases"`
	Extra         []Extra       `json:"additional,omitempty"`
}

func DefaultOptions() Options {
	return Options{Quick: []int{1, 3, 5, 10, 15, 30}, Days: 31, Shift: Shift{From: 540, To: 1080, LunchFrom: 780, LunchTo: 840}, Scale: 100, Warning: 30, Merge: 180, Idle: 3, ResetIdle: 5, Grace: 4, Dim: 58,
		Position: 4, X: 50, Y: 50, Alpha: 32, SoftAuto: true, AutoOpacity: true, NightEyes: true, NightFrom: 1320, NightTo: 420, Speed: 100, Fullscreen: Gentle, Meeting: Hold, Volume: 45}
}
func (s Options) Tr(ru, en string) string {
	if s.Locale != "" {
		if i := localeIndex(s.Locale); i >= 0 {
			if translation := dictionaries[i]()[en]; translation != "" {
				return translation
			}
		}
		return en
	}
	if s.Tajik {
		if v, ok := tajik[en]; ok {
			return v
		}
		return en
	}
	if s.EN {
		return en
	}
	return ru
}
func (s Settings) Label(k Kind) string {
	if k > Walk {
		return s.Extra[k-3].Name
	}
	return [3]string{s.Tr("Моргание", "Blink"), s.Tr("Взгляд вдаль", "Look away"), s.Tr("Ходьба", "Walk")}[k]
}
func (s Settings) N() Kind { return Kind(3 + len(s.Extra)) }
func (s *Settings) At(k Kind) *Timer {
	if k <= Walk {
		return &s.Timers[k]
	}
	return &s.Extra[k-3].Timer
}
func (s Settings) Clone() Settings {
	s.Week = maps.Clone(s.Week)
	s.Quick = slices.Clone(s.Quick)
	s.Extra = slices.Clone(s.Extra)
	s.Rules = slices.Clone(s.Rules)
	s.Excluded = slices.Clone(s.Excluded)
	for i, p := range s.Phrases {
		s.Phrases[i] = slices.Clone(p)
	}
	return s
}
func Tomorrow(now time.Time) string { return now.AddDate(0, 0, 1).Format(time.DateOnly) }
func suspended(off bool, until string, now time.Time) bool {
	return off || until > now.Format(time.DateOnly)
}
func (s Settings) Muted(now time.Time) bool { return suspended(s.Off, s.OffUntil, now) }
func (t Timer) Muted(now time.Time) bool    { return suspended(t.Disabled, t.Until, now) }
func (s Settings) Enabled(k Kind, now time.Time) bool {
	return k >= 0 && k < s.N() && !s.Muted(now) && !s.At(k).Muted(now)
}
func validDate(v string) bool {
	if v == "" {
		return true
	}
	_, err := time.Parse(time.DateOnly, v)
	return err == nil
}
func (t Timer) valid() bool {
	return t.EverySec == 0 && t.common() && t.Minutes >= 1 && t.Minutes <= 240 && t.Seconds >= 1 && t.Seconds <= 3600
}
func (t Timer) common() bool {
	return t.Level >= 0 && t.Level <= 3 && t.Counting >= 0 && t.Counting <= 2 && validDate(t.Until)
}

func (o Options) validate() error {
	invalidShift := !o.Shift.valid()
	for day, shift := range o.Week {
		if day < 1 || day > 7 || !shift.valid() {
			invalidShift = true
			break
		}
	}
	if invalidShift {
		return errors.New(o.Tr("Проверьте время смены и обеда", "Check shift and lunch times"))
	}
	if o.EN && o.Tajik || o.Locale != "" && (o.EN || o.Tajik || localeIndex(o.Locale) < 0) {
		return errors.New(o.Tr("выберите один язык", "Choose one language"))
	}
	if len(o.Quick) < 1 || len(o.Quick) > 10 {
		return errors.New(o.Tr("выберите от 1 до 10 отсрочек", "Choose 1 to 10 snooze options"))
	}
	for i, n := range o.Quick {
		if n < 1 || n > 240 || slices.Contains(o.Quick[:i], n) {
			return errors.New(o.Tr("отсрочки от 1 до 240 минут без повторов", "Use unique snooze times from 1 to 240 minutes"))
		}
	}
	for _, v := range [][3]int{
		{o.Graphics, 0, 2}, {o.Quality, 0, 3}, {o.FarView, 0, TextOnly}, {o.WalkView, 0, TextOnly}, {o.Days, 1, 127}, {o.Limit, 0, 1440}, {o.NoticeBlink, 0, 60}, {o.Theme, 0, 3}, {o.Scale, 100, 200}, {o.Warning, 0, 600}, {o.Merge, 0, 600}, {o.Idle, 1, 120}, {o.ResetIdle, 1, 240},
		{o.Grace, 1, 120}, {o.Dim, 0, 95}, {o.Position, 0, 11}, {o.Monitor, 0, 100}, {o.DisplayNumber, 0, 65535}, {o.X, 0, 100}, {o.Y, 0, 100}, {o.Alpha, 25, 100}, {o.EyeMode, Delicate, Prominent}, {o.NightFrom, 0, 1439}, {o.NightTo, 0, 1439},
		{o.Speed, 50, 200}, {o.Fullscreen, 0, 4}, {o.Meeting, 0, 4}, {o.Volume, 0, 100}, {o.Melody, 0, 4}, {o.Tone, 0, 5},
	} {
		if v[0] < v[1] || v[0] > v[2] {
			return fmt.Errorf(o.Tr("значение %d вне диапазона %d–%d", "%d is outside the range %d–%d"), v[0], v[1], v[2])
		}
	}
	if !validDate(o.OffUntil) || len(o.Extra) > MaxTimers-3 || len(o.Rules) > 80 || utf8.RuneCountInString(o.Name) > 32 {
		return errors.New(o.Tr("проверьте дополнительные настройки", "Check advanced settings"))
	}
	for _, e := range o.Extra {
		if !e.Timer.valid() || strings.TrimSpace(e.Name) == "" || utf8.RuneCountInString(e.Name) > 40 {
			return errors.New(o.Tr("неверный дополнительный таймер", "Invalid custom timer"))
		}
	}
	for _, r := range o.Rules {
		if r.Policy < 0 || r.Policy > 4 || !strings.HasSuffix(strings.ToLower(r.App), ".exe") || strings.ContainsAny(r.App, `\/:*?"<>|`) {
			return errors.New(o.Tr("укажите имя приложения с .exe", "Enter an application name ending in .exe"))
		}
	}
	for _, list := range o.Phrases {
		if len(list) > 100 {
			return errors.New(o.Tr("не более 100 фраз", "Up to 100 prompts"))
		}
		for _, p := range list {
			if utf8.RuneCountInString(p) > 160 {
				return errors.New(o.Tr("не более 160 знаков в строке", "Up to 160 characters per line"))
			}
		}
	}
	return nil
}
func (s Settings) Policy(exe string, full, meeting bool) int {
	for _, r := range s.Rules {
		if strings.EqualFold(r.App, exe) {
			return r.Policy
		}
	}
	if meeting {
		return s.Meeting
	}
	if full {
		return s.Fullscreen
	}
	return Allow
}
func (s Settings) ProfileCopy() Settings {
	s = s.Clone()
	s.OffUntil = ""
	for k := Kind(0); k < s.N(); k++ {
		s.At(k).Until = ""
	}
	return s
}
func (s Settings) WithoutPaths() Settings {
	s.Animation = ""
	s.CustomSound = ""
	if s.Melody == 4 {
		s.Melody = 0
	}
	return s
}
func (s Settings) Shared() Settings { s = s.ProfileCopy().WithoutPaths(); s.Name = ""; return s }
func (s Settings) Preset(i int) Settings {
	s = s.Clone()
	switch i {
	case 0:
		s.Timers = Defaults().Timers
		s.Warning = 30
		s.Watch = false
		s.Meeting = Hold
	case 1:
		s.Timers = [3]Timer{{EverySec: 15, Seconds: 3}, {Minutes: 15, Seconds: 20, Level: 1}, {Minutes: 25, Seconds: 300, Level: 2}}
		s.Watch = true
		s.Warning = 45
	case 2:
		for k := Kind(0); k < s.N(); k++ {
			s.At(k).Level = 0
		}
		s.Fullscreen = Gentle
		s.Watch = false
		s.Confirm = false
		s.StartSound = false
		s.Sound = false
		s.BlinkSound = false
	case 3:
		s.Timers = [3]Timer{{EverySec: 60, Seconds: 3}, {Minutes: 30, Seconds: 30}, {Minutes: 45, Seconds: 240, Level: 1}}
		s.Watch = false
	}
	if i != 2 {
		s.SetIntensity([]int{1, 2, 1, 0}[i])
	}
	return s
}
