package act

import (
	"gobjection/characters"
	"time"
)

type KindType string

const (
	DialogKind KindType = "dialog"
)

type Act struct {
	Kind   KindType `json:"kind"`
	Sound  string   `json:"sound"`
	Dialog *Dialog  `json:"dialog,omitzero"`
}

type Dialog struct {
	ID      characters.Character `json:"id"`
	Name    string               `json:"name"`
	Content []DialogContent      `json:"content"`
}

type DialogContent struct {
	Type   string    `json:"type"`
	Effect string    `json:"effect"`
	Line   string    `json:"line"`
	Color  string    `json:"color"`
	Speed  time.Time `json:"speed"`
	Delay  time.Time `json:"delay"`
}
