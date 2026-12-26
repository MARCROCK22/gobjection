package main

import (
	"image"
	"image/color"
	"io"
	"strings"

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

// photoShadow is what darkens the scene behind a photo.
var photoShadow = image.NewUniform(color.RGBA{A: 0xb0})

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
	if frame.Photo != nil {
		p.drawPhoto(frame.Photo)
	}
	p.drawText(frame.Page, frame.Typed, frame.ElapsedMs)
	return p.canvas
}

// drawPhoto darkens what there is and draws a photo in the center.
func (p *Painter) drawPhoto(photo image.Image) {
	canvas := p.canvas.Bounds()
	draw.Draw(p.canvas, canvas, photoShadow, image.Point{}, draw.Over)
	corner := canvas.Size().Sub(photo.Bounds().Size()).Div(2)
	draw.Draw(p.canvas, photo.Bounds().Add(corner), photo, image.Point{}, draw.Src)
}

// drawText draws the first characters of a page. The place of each one depends
// on the whole line, so that they do not move while the rest is typed.
func (p *Painter) drawText(page Page, typed int, elapsedMs float64) {
	font := textFont()
	start := 0 // character of the page where the line starts
	for i, line := range strings.Split(page.Text, "\n") {
		chars := []rune(line)
		styles := page.Styles
		if styles != "" {
			styles = styles[start : start+len(chars)]
		}
		glyphs, width := font.layoutStyled(line, styles, page.RTL)
		origin := fixed.P(textX, textY+i*lineHeight)
		if page.RTL {
			origin.X = fixed.I(videoWidth-textX) - width
		}
		letters := movingTogether(chars)
		for _, glyph := range glyphs {
			if start+glyph.Index < typed {
				style := styles.of(glyph.Index)
				offset := style.offset(start+letters[glyph.Index], elapsedMs)
				font.draw(p.canvas, origin.Add(offset), glyph, style)
			}
		}
		start += len(chars) + 1 // and the line break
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
			continue
		}
		bounds := layer.Image.Bounds()
		draw.Draw(composed, bounds.Add(image.Pt(layer.X, layer.Y)), layer.Image, bounds.Min, draw.Over)
	}

	scaled := image.NewRGBA(image.Rect(0, 0, videoWidth, videoHeight))
	draw.NearestNeighbor.Scale(scaled, scaled.Bounds(), composed, composed.Bounds(), draw.Src, nil)
	return scaled
}
