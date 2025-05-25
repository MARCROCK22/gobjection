package parser

import (
	"gobjection/characters"
	"time"
)

type KindTyp string

const (
    DialogKind KindTyp = "dialog"
)

type JSONFile struct {
    Opts Options `json:"options"`
    Data []Act   `json:"data"`
}

type Options struct {
    FPS        int           `json:"fps,omitempty"`
    OutputFile string        `json:"output_file,omitempty"`
    CharMap    CharactersMap `json:"characters_map,omitzero"`
}

type CharactersMap map[string]characters.Character

type Act struct {
    Kind   KindTyp `json:"kind"`
    Dialog *Dialog `json:"dialog,omitzero"`
}

type Dialog struct {
    ID		string			`json:"id"` // CharactersMap key
    Name	string			`json:"name"`
	Content []DialogContent	`json:"content"`
}

type DialogContent struct {
	Type	string		`json:"type"`
	Effect	string		`json:"effect"`
	Line	string		`json:"line"`
	Speed	time.Time	`json:"speed"`
	Delay	time.Time	`json:"delay"`
}

