package characters

type Character int

const (
	Phoenix Character = iota + 1
	Klavier
	Edgeworth
)

func (c Character) String() string {
	switch c {
	case Phoenix:
		return "phoenix"
	case Klavier:
		return "klavier"
	case Edgeworth:
		return "edgeworth"
	default:
		return "unknown"
	}
}

// Validate checks if the character is valid.
func (c Character) Validate() bool {
	switch c {
	case Phoenix, Klavier, Edgeworth:
		return true
	default:
		return false
	}
}

// AllCharacters returns a slice of all valid characters.
func AllCharacters() []Character {
	return []Character{
		Phoenix,
		Klavier,
		Edgeworth,
	}
}

// FromString converts a string to a Character type. It returns ok as false if the string does not match any character.
func FromString(s string) (Character, bool) {
	switch s {
	case "phoenix":
		return Phoenix, true
	case "klavier":
		return Klavier, true
	case "edgeworth":
		return Edgeworth, true
	default:
		return 0, false
	}
}

// FromInt converts an integer to a Character type. It returns ok as false if the integer does not match any character.
func FromInt(i int) (Character, bool) {
	switch i {
	case 1:
		return Phoenix, true
	case 2:
		return Klavier, true
	case 3:
		return Edgeworth, true
	default:
		return 0, false
	}
}
