package act

import (
	"time"
)

type KindTyp string

const (
    DialogKind KindTyp = "dialog"
)

type Act struct {
    Kind   KindTyp `json:"kind"`
    Sound  string  `json:"sound"`
    Dialog *Dialog `json:"dialog,omitzero"`
}

type Dialog struct {
    ID		string			`json:"id"`
    Name	string			`json:"name"`
    Content	[]DialogContent		`json:"content"`
}

type DialogContent struct {
    Type	string		`json:"type"`
    Effect	string		`json:"effect"`
    Line	string		`json:"line"`
    Speed	time.Time	`json:"speed"`
    Delay	time.Time	`json:"delay"`
}

