package main

import (
	"image"
	"log"
)

const (
	fps     = 18
	frameMs = 1_000.0 / fps
)

// Video is the timeline of a script: what to show on every frame and which
// sounds to play.
type Video struct {
	frames []Frame
	audios []AudioInput
}

// Frame is everything that determines how a frame looks, so equal frames are
// drawn the same.
type Frame struct {
	Scene
	Text string
}

// Scene is a frame without its text.
type Scene struct {
	Character *Character
	Sprite    *image.Paletted
	Textbox   bool
}

func NewVideo(options VideoOptions) *Video {
	video := &Video{}
	for _, data := range options.Data {
		switch data.Kind {
		case "dialog":
			video.addDialog(data)
		case "animation":
			video.addAnimation(data)
		default:
			log.Panicf("unknown data kind: %s", data.Kind)
		}
	}
	return video
}

func (v *Video) addAnimation(data Data) {
	character := loadCharacter(data.CharacterName)
	animation := findAnimation(data.AnimationName)
	sprites := loadSprites(animation.Gif)

	v.addAudio(animation.Sound, v.durationMs())
	for elapsedMs := 0.0; ; elapsedMs += frameMs {
		sprite, ok := sprites.at(elapsedMs)
		if !ok {
			break
		}
		v.frames = append(v.frames, Frame{Scene: Scene{Character: character, Sprite: sprite}})
	}
}

func (v *Video) addDialog(data Data) {
	character := loadCharacter(data.CharacterName)
	elapsedMs := 0.0
	addFrame := func(sprites *Sprites, text string) {
		scene := Scene{Character: character, Sprite: sprites.loopAt(elapsedMs), Textbox: true}
		v.frames = append(v.frames, Frame{Scene: scene, Text: text})
		elapsedMs += frameMs
	}

	for _, page := range paginate(loadFontFace(fontPath, fontSize), data.Content) {
		chars := []rune(page)
		v.addBlips(character.Blip, len(chars))

		for typingMs := 0.0; ; typingMs += frameMs {
			typed := int(typingMs / typingSpeedMs)
			if typed >= len(chars) {
				break
			}
			addFrame(character.Talk, string(chars[:typed]))
		}

		// The step that completes the text has no frame of its own: the
		// character is already idle by then.
		elapsedMs += frameMs
		for range int(pageIdleMs / frameMs) {
			addFrame(character.Idle, page)
		}
	}
}

// addBlips plays a blip for every two characters typed from now on.
func (v *Video) addBlips(path string, chars int) {
	startMs := v.durationMs()
	for i := range chars / 2 {
		v.addAudio(path, startMs+(2*i+1)*typingSpeedMs)
	}
}

func (v *Video) addAudio(path string, offsetMs int) {
	v.audios = append(v.audios, AudioInput{Path: path, OffsetMs: offsetMs})
}

// durationMs is the length of the video so far.
func (v *Video) durationMs() int {
	return int(float64(len(v.frames)) * 1_000 / fps)
}
