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
	videoWidth  = sceneWidth * sceneScale
	videoHeight = sceneHeight * sceneScale

	textX      = 36  // distance to the side where lines start
	textY      = 300 // baseline of the first line
	lineHeight = 30

	maxScenes = 64 // how many are kept, of 768 KB each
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
	background := 0
	if frame.Scene[background] != p.last.Scene[background] {
		clear(p.scenes) // scenes are only reused while the camera is still
	}
	p.last = frame

	scene := p.scene(frame.Scene)
	copy(p.canvas.Pix, scene.Pix)
	if frame.Shake != (image.Point{}) {
		// What the scene leaves uncovered keeps showing it in its place.
		shaken := scene.Bounds().Add(frame.Shake.Mul(sceneScale))
		draw.Draw(p.canvas, shaken, scene, image.Point{}, draw.Src)
	}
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
		if len(p.scenes) == maxScenes {
			clear(p.scenes)
		}
		img = composeScene(scene)
		p.scenes[scene] = img
	}
	return img
}

func composeScene(scene Scene) *image.RGBA {
	composed := image.NewRGBA(image.Rect(0, 0, sceneWidth, sceneHeight))
	for _, layer := range scene {
		if layer.Image == nil {
			break
		}
		bounds := layer.Image.Bounds()
		position := bounds.Sub(bounds.Min).Add(image.Pt(layer.X, layer.Y))
		draw.Draw(composed, position, layer.Image, bounds.Min, draw.Over)
	}

	scaled := image.NewRGBA(image.Rect(0, 0, videoWidth, videoHeight))
	draw.NearestNeighbor.Scale(scaled, scaled.Bounds(), composed, composed.Bounds(), draw.Src, nil)
	return scaled
}
