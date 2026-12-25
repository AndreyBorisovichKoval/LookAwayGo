package core

var Languages = [...]string{"Русский", "English", "Тоҷикӣ", "Español", "Português (Brasil)", "Français", "Italiano", "Deutsch", "Polski", "Türkçe", "O‘zbekcha", "Қазақша", "Українська", "Беларуская", "简体中文", "日本語"}

func (s Settings) Language() int {
	if s.Locale != "" {
		if i := localeIndex(s.Locale); i >= 0 {
			return i + 3
		}
		return 1
	}
	if s.Tajik {
		return 2
	}
	if s.EN {
		return 1
	}
	return 0
}

const (
	SceneWithText = iota
	SceneOnly
	TextOnly
)

func (s Settings) BreakView(k Kind) int {
	switch k {
	case Far:
		return s.FarView
	case Walk:
		return s.WalkView
	}
	return TextOnly
}
