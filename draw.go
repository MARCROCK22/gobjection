package main

import (
	"image"
	"io"
	"strings"
	"unicode/utf8"

	"golang.org/x/image/draw"
	"golang.org/x/image/math/fixed"
)

const (
	// The assets are pixel art made for this resolution. Scenes are composed
	// at that size and then scaled up; only the text is drawn at full size.
	sceneWidth  = 256
	sceneHeight = 192
	sceneScale  = 2

	videoWidth  = sceneWidth * sceneScale
	videoHeight = sceneHeight * sceneScale

	textX      = 36  // distance to the side where lines start
	textY      = 300 // baseline of the first line
	lineHeight = 30
)

// Painter draws frames, reusing everything it can from the previous ones.
type Painter struct {
	canvas *image.RGBA
	last   Frame // what canvas currently shows
	scenes map[Scene]*image.RGBA
}

func NewPainter() *Painter {
	canvas := image.NewRGBA(image.Rect(0, 0, videoWidth, videoHeight))
	return &Painter{canvas: canvas, scenes: make(map[Scene]*image.RGBA)}
}

// WriteFrames writes the frames to w as raw RGBA pixels.
func (p *Painter) WriteFrames(w io.Writer, frames []Frame) error {
	for _, frame := range frames {
		if _, err := w.Write(p.Paint(frame).Pix); err != nil {
			return err
		}
	}
	return nil
}

// Paint returns the image of a frame, valid until the next call.
func (p *Painter) Paint(frame Frame) *image.RGBA {
	if frame == p.last {
		return p.canvas
	}
	if frame.Character != p.last.Character {
		clear(p.scenes) // scenes are only reused while the same character is on screen
	}
	p.last = frame

	copy(p.canvas.Pix, p.scene(frame.Scene).Pix)
	p.drawText(frame.Page, frame.Typed)
	return p.canvas
}

// drawText draws the first characters of a page. The place of each one depends
// on the whole line, so that they do not move while the rest is typed.
func (p *Painter) drawText(page Page, typed int) {
	font := textFont()
	for i, line := range strings.Split(page.Text, "\n") {
		glyphs, width := font.layout(line, page.RTL)
		origin := fixed.P(textX, textY+i*lineHeight)
		if page.RTL {
			origin.X = fixed.I(videoWidth-textX) - width
		}
		for _, glyph := range glyphs {
			if glyph.Index < typed {
				font.draw(p.canvas, origin, glyph)
			}
		}
		typed -= utf8.RuneCountInString(line) + 1 // and the line break
	}
}

func (p *Painter) scene(scene Scene) *image.RGBA {
	img, ok := p.scenes[scene]
	if !ok {
		img = composeScene(scene)
		p.scenes[scene] = img
	}
	return img
}

func composeScene(scene Scene) *image.RGBA {
	composed := image.NewRGBA(image.Rect(0, 0, sceneWidth, sceneHeight))
	drawLayer := func(layer image.Image, x, y int) {
		position := layer.Bounds().Sub(layer.Bounds().Min).Add(image.Pt(x, y))
		draw.Draw(composed, position, layer, layer.Bounds().Min, draw.Over)
	}

	character := scene.Character
	drawLayer(character.Background, 0, 0)
	drawLayer(scene.Sprite, 0, 0)
	drawLayer(character.Bench, character.BenchX, 0)
	if scene.Textbox {
		textbox := character.Textbox
		drawLayer(textbox, 0, sceneHeight-textbox.Bounds().Dy())
	}

	scaled := image.NewRGBA(image.Rect(0, 0, videoWidth, videoHeight))
	draw.NearestNeighbor.Scale(scaled, scaled.Bounds(), composed, composed.Bounds(), draw.Src, nil)
	return scaled
}
