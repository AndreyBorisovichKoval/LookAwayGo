package core

import (
	"encoding/json"
	"testing"
)

func TestWindowsLocales(t *testing.T) {
	for tag, want := range map[string]int{"ru-RU": 0, "en-GB": 1, "tg-Cyrl-TJ": 2, "es-MX": 3, "pt-BR": 4, "fr-CA": 5, "it-IT": 6, "de-DE": 7, "pl": 8, "tr-TR": 9, "uz-Latn-UZ": 10, "kk-KZ": 11, "uk-UA": 12, "be-BY": 13, "zh-CN": 14, "zh-Hans-SG": 14, "ja-JP": 15, "zh-Hant-TW": 1, "uz-Cyrl-UZ": 1, "fi-FI": 1, "": 1} {
		if got := LocaleForWindows(tag); got != want {
			t.Errorf("%s = %d", tag, got)
		}
	}
	for i, src := range []string{`{"version":2}`, `{"version":2,"english":true}`, `{"version":2,"tajik":true}`} {
		s := Defaults()
		s.SetLanguage(15)
		if json.Unmarshal([]byte(src), &s) != nil || s.Language() != i {
			t.Fatalf("overrode existing locale %d", i)
		}
	}
	s := Defaults()
	s.SetLanguage(12)
	s.SetLanguage(0)
	if s.Language() != 0 || s.Locale != "" {
		t.Fatal("failed to return to Russian")
	}
}
