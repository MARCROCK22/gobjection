package main

import (
	"image"
	"log"
)

const (
	fontPath    = "assets/textbox/font/igiari-cyrillic/igiari-cyrillic.ttf"
	textboxPath = "assets/textbox/mainbox.png"

	maleBlip   = "assets/sound/sfx-blipmale.wav"
	femaleBlip = "assets/sound/sfx-blipfemale.wav"
)

// characterAssets lists the files needed to put someone on screen.
type characterAssets struct {
	Background    string
	Bench         string
	BenchCentered bool // the bench is otherwise aligned to the left edge
	TalkGif       string
	IdleGif       string
	Blip          string // sound played while the character talks
}

var characters = map[string]characterAssets{
	"phoenix": {
		Background: "assets/bg/bg_left.png",
		Bench:      "assets/fg/aj_bench_left.png",
		TalkGif:    "assets/characters/phoenix/phoenix-normal-talk.gif",
		IdleGif:    "assets/characters/phoenix/phoenix-normal-idle.gif",
		Blip:       maleBlip,
	},
	"maya": {
		Background:    "assets/bg/bg_center.png",
		Bench:         "assets/fg/witness_stand.png",
		BenchCentered: true,
		TalkGif:       "assets/characters/maya/maya-normal-talk.gif",
		IdleGif:       "assets/characters/maya/maya-normal-idle.gif",
		Blip:          femaleBlip,
	},
	"klavier": {
		Background: "assets/bg/bg_right.png",
		Bench:      "assets/fg/aj_bench_right.png",
		TalkGif:    "assets/characters/klavier/klavier-normal-talk.gif",
		IdleGif:    "assets/characters/klavier/klavier-normal-idle.gif",
		Blip:       maleBlip,
	},
}

// Animation is a one-shot GIF with its sound effect.
type Animation struct {
	Gif   string
	Sound string
}

var animations = map[string]Animation{
	"phoenix-deskslam": {
		Gif:   "assets/characters/phoenix/phoenix-deskslam.gif",
		Sound: "assets/sound/sfx-deskslam.wav",
	},
	"klavier-guitar": {
		Gif:   "assets/characters/klavier/klavier-guitars.gif",
		Sound: "assets/sound/sfx-guitar.mp3",
	},
}

// Character is someone on screen, with everything around them.
type Character struct {
	Background image.Image
	Bench      image.Image
	BenchX     int
	Textbox    image.Image
	Talk       *Sprites
	Idle       *Sprites
	Blip       string
}

var loadCharacter = memoize(func(name string) *Character {
	assets, ok := characters[name]
	if !ok {
		log.Panicf("unknown character name: %s", name)
	}

	bench := decodeImage(assets.Bench)
	benchX := 0
	if assets.BenchCentered {
		benchX = (sceneWidth - bench.Bounds().Dx()) / 2
	}
	return &Character{
		Background: decodeImage(assets.Background),
		Bench:      bench,
		BenchX:     benchX,
		Textbox:    decodeImage(textboxPath),
		Talk:       decodeSprites(assets.TalkGif),
		Idle:       decodeSprites(assets.IdleGif),
		Blip:       assets.Blip,
	}
})

func findAnimation(name string) Animation {
	animation, ok := animations[name]
	if !ok {
		log.Panicf("unknown animation name: %s", name)
	}
	return animation
}
