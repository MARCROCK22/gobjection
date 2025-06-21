package act

import (
	"gobjection/characters"
	"time"
)

type Act struct {
	Kind        KindType `json:"kind"`
	Dialog      *Dialog  `json:"dialog,omitzero"`
	TimeElapsed float64  `json:"time_elapsed"`
}

type Dialog struct {
	ID      characters.Character `json:"id"`
	Name    string               `json:"name"`
	Content []DialogContent      `json:"content"`
}

type DialogContent struct {
	Type   DialogType    `json:"type"`
	Effect string        `json:"effect"`
	Line   string        `json:"line"`
	Color  string        `json:"color"`
	Speed  time.Duration `json:"speed"`
	Delay  time.Duration `json:"delay"`
	State  string        `json:"animation"`
}
