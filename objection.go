package main

import (
	"cmp"
	"strings"
)

const (
	// An automatic shout needs the model to be this sure that the text is
	// negative, like in objection_engine.
	objectionConfidence = 0.5
	// These dialogs have to pass before the first automatic shout, and between a
	// shout and the next automatic one.
	dialogsBetweenShouts = 2
)

// calmSongs are the ones of each game that a shout interrupts, and tenseSong is
// the one that plays from then on.
var calmSongs = map[string]bool{"trial": true, "cross-moderato": true}

const tenseSong = "objection"

// Speaker is who says a dialog. Two of them may share a character.
type Speaker struct{ character, name string }

// objects tells whether a dialog deserves a shout: somebody answers something
// negative to somebody else.
func (v *Video) objects(data Data, character *Character) bool {
	if !v.autoObjection ||
		v.dialogsSinceShout < dialogsBetweenShouts ||
		v.speaker == speakerOf(data) ||
		cmp.Or(data.Location, character.Location) == "judge" {
		return false
	}
	guess := v.guessOf(withoutMarks(data.Content))
	return guess.Sentiment == Negative && guess.Confidence > objectionConfidence
}

func speakerOf(data Data) Speaker {
	return Speaker{data.CharacterName, data.Name}
}

// addObjection shouts with the voice of a character. If the music was calm, it
// stops, and the tense one starts after the shout.
func (v *Video) addObjection(characterName string) {
	game, song, _ := strings.Cut(v.song.name, "/")
	tense := game + "/" + tenseSong
	changes := calmSongs[song] && v.songs()[tense] != ""
	if changes {
		v.endSong()
	}
	v.addExclamation(Data{Content: "objection", CharacterName: characterName})
	if changes {
		v.startSong(tense)
	}
}
