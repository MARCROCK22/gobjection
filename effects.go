package main

import (
	"cmp"
	"image"
	"image/color"
	"log"
	"math"
	"path/filepath"
	"strings"

	"golang.org/x/image/draw"
)

const (
	exclamationMs = 1_300
	stillBubbleMs = 720 // how long the bubbles that are not GIFs are shown
)

// loadBubble returns what is seen in an exclamation. If it is not a GIF, it can
// have any size.
var loadBubble = memoize(func(path string) *Sprites {
	if isGif(path) {
		return loadSprites(path)
	}
	img := shrink(loadImage(path), sceneWidth, sceneHeight)
	return &Sprites{images: []image.Image{img}, endsMs: []int{stillBubbleMs}}
})

func isGif(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".gif")
}

// shrink returns an image scaled to fit in a size.
func shrink(img image.Image, maxWidth, maxHeight int) image.Image {
	width, height := img.Bounds().Dx(), img.Bounds().Dy()
	scale := min(float64(maxWidth)/float64(width), float64(maxHeight)/float64(height))
	shrunk := image.NewRGBA(image.Rect(0, 0,
		max(1, int(math.Round(float64(width)*scale))),
		max(1, int(math.Round(float64(height)*scale))),
	))
	draw.CatmullRom.Scale(shrunk, shrunk.Bounds(), img, img.Bounds(), draw.Src, nil)
	return shrunk
}

func (v *Video) addExclamation(data Data) {
	bubblePath := choose("exclamation", v.bubbles(), data.Content)
	bubble := loadBubble(bubblePath)
	voice, ok := v.voices()[data.Content+"-"+data.CharacterName]
	if !ok {
		if data.CharacterName != "" {
			choose("character", v.characters, data.CharacterName)
		}
		voice = cmp.Or(v.voices()[data.Content], v.voices()["objection-generic"])
	}

	v.dialogsSinceShout = -1 // the next one is what is shouted
	v.endEvidence()
	startMs := v.durationMs()
	v.addAudio(voice, startMs)
	scene := v.lastScene()
	for elapsedMs := range framesIn(exclamationMs) {
		frame := Frame{Scene: scene}
		if img, ok := bubble.at(elapsedMs); ok {
			bounds := img.Bounds()
			frame.add(img, (sceneWidth-bounds.Dx())/2, (sceneHeight-bounds.Dy())/2)
		}
		v.frames = append(v.frames, frame)
	}
	if !isGif(bubblePath) {
		v.shake(startMs) // the GIFs already move
	}
}

func (v *Video) addGavel(data Data) {
	background := loadImage("assets/gavel_slam/gavel_slam_bg.png")
	block := loadImage("assets/gavel_slam/gavel_slam_block.png")
	up := loadImage("assets/gavel_slam/gavel_slam_gavel_1.png")
	down := loadImage("assets/gavel_slam/gavel_slam_gavel_2.png")
	impact := loadImage("assets/gavel_slam/gavel_slam_gavel_3.png")

	v.endEvidence()
	show := func(ms int, layers ...image.Image) {
		var frame Frame
		for _, layer := range layers {
			frame.add(layer, 0, 0)
		}
		for range framesIn(ms) {
			v.frames = append(v.frames, frame)
		}
	}

	show(300, background, block)
	show(60, background, block, up)
	times := max(1, data.Times)
	for i := range times {
		show(60, background, block, down)
		slamMs := v.durationMs()
		if i < times-1 {
			show(170, impact)
			show(60, background, block, down)
			show(170, background, block, up)
		} else {
			show(780, impact)
		}
		v.addAudio(findSound("gavel"), slamMs)
		v.shake(slamMs)
	}
}

const (
	letterSlamMs     = 200     // how long a letter takes to get to its place
	letterStartScale = 8.0 / 3 // how much bigger it is at first
	verdictMs        = 2_000   // how long the verdict stays once it is complete
)

func (v *Video) addVerdict(data Data) {
	text := singleLine(data.Content)
	if text == "" {
		return
	}

	v.endEvidence()
	scene := v.lastScene()
	add := func(verdict image.Image) {
		frame := Frame{Scene: scene}
		frame.add(verdict, 0, 0)
		v.frames = append(v.frames, frame)
	}

	verdict := newVerdict(text, data.Guilty)
	var slamsMs []int
	slammed := 0
	for _, end := range verdict.slams {
		for elapsedMs := range framesIn(letterSlamMs) {
			scale := letterStartScale + (1-letterStartScale)*elapsedMs/letterSlamMs
			add(verdict.draw(slammed, end, scale))
		}
		slammed = end
		slamsMs = append(slamsMs, v.durationMs())
	}
	complete := verdict.draw(slammed, slammed, 1)
	for range framesIn(verdictMs) {
		add(complete)
	}
	for _, slamMs := range slamsMs {
		v.addAudio(findSound("guilty"), slamMs)
		v.shake(slamMs)
	}
}

// Testimony is a text that blinks in a corner.
type Testimony struct {
	text  string
	start int // first frame
}

const (
	testimonyShownMs  = 1_430
	testimonyHiddenMs = 340
)

func (v *Video) startTestimony(text string) {
	text = singleLine(text)
	if text != "" {
		v.testimony = Testimony{text: text, start: len(v.frames)}
		v.addAudio(findSound("testimony"), v.durationMs())
	}
}

func (v *Video) endTestimony() {
	if v.testimony.text == "" {
		return
	}
	label := drawTestimony(v.testimony.text)
	for i := v.testimony.start; i < len(v.frames); i++ {
		elapsedMs := int(float64(i-v.testimony.start) * frameMs)
		if elapsedMs%(testimonyShownMs+testimonyHiddenMs) < testimonyShownMs {
			v.frames[i].Scene[labelLayer].Image = label
		}
	}
	v.testimony = Testimony{}
}

const (
	evidenceY      = 13
	evidenceLeftX  = 13
	evidenceRightX = 173
	evidenceBorder = 3
)

// Evidence is an image that someone shows, on the side where they are not.
type Evidence struct {
	path  string
	right bool
	start int // first frame
}

func (v *Video) startEvidence(path, location string) {
	loadEvidence(path) // it is not needed yet, but it may not exist
	v.evidence = Evidence{path: path, right: location != "right", start: len(v.frames)}
	v.addAudio(findSound("evidenceshoop"), v.durationMs())
}

func (v *Video) endEvidence() {
	evidence := v.evidence
	v.evidence = Evidence{}
	if evidence.path == "" {
		return
	}

	side, x := "left", evidenceLeftX
	if evidence.right {
		side, x = "right", evidenceRightX
	}
	enter := loadSprites("assets/evidence/evidence-in-" + side + ".gif")
	leave := loadSprites("assets/evidence/evidence-out-" + side + ".gif")
	box := loadEvidence(evidence.path)
	leaveStart := len(v.frames) - framesBefore(leave.durationMs())
	for i := evidence.start; i < len(v.frames); i++ {
		if sprite, ok := enter.at(float64(i-evidence.start) * frameMs); ok {
			v.frames[i].add(sprite, 0, 0)
		} else if i < leaveStart {
			v.frames[i].add(box, x, evidenceY)
		} else if sprite, ok := leave.at(float64(i-leaveStart) * frameMs); ok {
			v.frames[i].add(sprite, 0, 0)
		}
	}
}

// loadEvidence returns an image inside of its box.
var loadEvidence = memoize(func(path string) image.Image {
	background := loadImage("assets/evidence/evidence-bg.png")
	box := image.NewRGBA(background.Bounds())
	draw.Draw(box, box.Bounds(), background, background.Bounds().Min, draw.Src)

	inside := box.Bounds().Inset(evidenceBorder)
	img := shrink(decodeImage(path), inside.Dx(), inside.Dy())
	center := inside.Min.Add(inside.Size().Sub(img.Bounds().Size()).Div(2))
	draw.Draw(box, img.Bounds().Add(center), img, image.Point{}, draw.Over)
	return box
})

const (
	photoMs     = 2_500
	photoMargin = 11 // pixels, between the photo and the sides of the video
	photoBorder = 5
)

// photoScales are the sizes of a photo in its first frames, while it grows.
var photoScales = []float64{0.35, 0.65, 0.85, 0.95}

// addPhoto shows some evidence over the last scene, as large as it fits.
func (v *Video) addPhoto(data Data) {
	if data.Evidence == "" {
		log.Panic("it needs the path of an image in \"evidence\"")
	}
	photos := loadPhotos(data.Evidence)

	v.endEvidence()
	v.addAudio(findSound("evidenceshoop"), v.durationMs())
	scene := v.lastScene()
	for range framesIn(photoMs) {
		v.frames = append(v.frames, Frame{Scene: scene, Photo: photos[0]})
		if len(photos) > 1 {
			photos = photos[1:]
		}
	}
}

// loadPhotos returns an image with a border in each of the sizes that it has
// while it grows, and in the final one.
var loadPhotos = memoize(func(path string) []image.Image {
	const margins = 2 * (photoMargin + photoBorder)
	whole := shrink(decodeImage(path), videoWidth-margins, videoHeight-margins)
	var photos []image.Image
	for _, scale := range photoScales {
		size := whole.Bounds().Size()
		smaller := shrink(whole, int(float64(size.X)*scale), int(float64(size.Y)*scale))
		photos = append(photos, withBorder(smaller))
	}
	return append(photos, withBorder(whole))
})

func withBorder(img image.Image) image.Image {
	framed := image.NewRGBA(image.Rectangle{Max: img.Bounds().Size().Add(image.Pt(2*photoBorder, 2*photoBorder))})
	draw.Draw(framed, framed.Bounds(), image.White, image.Point{}, draw.Src)
	inside := framed.Bounds().Inset(photoBorder)
	draw.Draw(framed, inside, image.NewUniform(color.Gray{Y: 0x80}), image.Point{}, draw.Src) // like the box
	draw.Draw(framed, inside, img, img.Bounds().Min, draw.Over)
	return framed
}

// flashes cover the scene for a frame each.
var flashes = []image.Image{
	image.NewUniform(color.White),
	image.NewUniform(color.Alpha{A: 0x80}),
}

// flash turns white the frames that there are at ms.
func (v *Video) flash(ms int) {
	for i, frame := range v.framesFrom(ms, len(flashes)) {
		frame.add(flashes[i], 0, 0)
	}
}

// shakes are how far the scene goes in each frame.
var shakes = []image.Point{{3, -2}, {-3, 1}, {2, 3}, {-1, -2}}

// shake moves the frames that there are at ms.
func (v *Video) shake(ms int) {
	for i, frame := range v.framesFrom(ms, len(shakes)) {
		frame.Shake = shakes[i]
	}
}
