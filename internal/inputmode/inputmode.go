package inputmode

type State int

const (
	Unknown State = iota
	Alnum
	Native
)

func (s State) String() string {
	switch s {
	case Alnum:
		return "en"
	case Native:
		return "ja"
	}
	return "?"
}

func (s State) Symbol() string {
	switch s {
	case Alnum:
		return "A"
	case Native:
		return "あ"
	}
	return "?"
}

type Token string
