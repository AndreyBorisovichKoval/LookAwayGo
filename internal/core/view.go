package core

var Languages = [...]string{"Русский", "English", "Тоҷикӣ"}

func (s Settings) Language() int {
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
