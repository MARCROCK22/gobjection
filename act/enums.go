package act

type KindType string

const (
	DialogKind KindType = "dialog"
)

type DialogType string

const (
	VideoDialog   DialogType = "video"
	MessageDialog DialogType = "message"
)
