package core

import (
	"embed"
	"encoding/json"
	"slices"
	"strings"
	"sync"
)

// The first three languages retain their on-disk flags for older profiles.
// Additional languages use stable BCP 47 identifiers, never menu positions.
var localeCodes = [...]string{"es", "pt-BR", "fr", "it", "de", "pl", "tr", "uz", "kk", "uk", "be", "zh-Hans", "ja"}

//go:embed locales/*.json
var catalogs embed.FS

var dictionaries [len(localeCodes)]func() map[string]string

func init() {
	for i, code := range localeCodes {
		dictionaries[i] = sync.OnceValue(func() map[string]string {
			bytes, err := catalogs.ReadFile("locales/" + code + ".json")
			var messages map[string]string
			if err != nil || json.Unmarshal(bytes, &messages) != nil {
				return nil
			}
			return messages
		})
	}
}

func localeIndex(code string) int { return slices.Index(localeCodes[:], code) }

func (s *Settings) SetLanguage(i int) {
	if i < 0 || i >= len(Languages) {
		return
	}
	s.EN, s.Tajik, s.Locale = i == 1, i == 2, ""
	if i >= 3 {
		s.Locale = localeCodes[i-3]
	}
}

// Only Simplified Chinese and Latin Uzbek are bundled.
func LocaleForWindows(tag string) int {
	tag = strings.ToLower(strings.ReplaceAll(tag, "_", "-"))
	lang, _, _ := strings.Cut(tag, "-")
	switch lang {
	case "ru":
		return 0
	case "en":
		return 1
	case "tg":
		return 2
	case "pt":
		lang = "pt-BR"
	case "zh":
		if strings.Contains(tag, "-hant") || tag == "zh-tw" || tag == "zh-hk" || tag == "zh-mo" {
			return 1
		}
		lang = "zh-Hans"
	case "uz":
		if strings.Contains(tag, "-cyrl") || strings.Contains(tag, "-arab") {
			return 1
		}
	}
	if i := localeIndex(lang); i >= 0 {
		return i + 3
	}
	return 1
}
