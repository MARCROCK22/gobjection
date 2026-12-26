package main

import (
	"image"
	"image/color"
	"sync"

	"golang.org/x/image/draw"
)

const (
	textboxHeight = 64

	nametagY        = 117 // over the top edge of the textbox
	nametagHeight   = 14
	nametagBaseline = 10
	nametagPadding  = 4
	maxNameWidth    = 160

	arrowY     = 172
	arrowX     = 238
	arrowXRTL  = 3
	arrowWidth = 15
)

// addTextbox puts the textbox in front of a scene, without its text.
func (s *Scene) addTextbox(nametag Layer) {
	s.add(loadImage("assets/textbox/mainbox.png"), 0, sceneHeight-textboxHeight)
	s.add(nametag.Image, nametag.X, nametag.Y)
}

// addArrow shows that the text of the textbox is complete.
func (s *Scene) addArrow(rtl bool, elapsedMs float64) {
	if rtl {
		s.add(mirroredArrow().loopAt(elapsedMs), arrowXRTL, arrowY)
	} else {
		s.add(loadSprites(arrowPath).loopAt(elapsedMs), arrowX, arrowY)
	}
}

const arrowPath = "assets/textbox/arrow.gif"

var mirroredArrow = sync.OnceValue(func() *Sprites {
	arrow := loadSprites(arrowPath)
	mirrored := &Sprites{endsMs: arrow.endsMs}
	for _, img := range arrow.images {
		bounds := img.Bounds()
		flipped := image.NewRGBA(image.Rect(0, 0, arrowWidth, bounds.Max.Y))
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				flipped.Set(arrowWidth-1-x, y, img.At(x, y))
			}
		}
		mirrored.images = append(mirrored.images, flipped)
	}
	return mirrored
})

var nametagLettering = sync.OnceValue(func() *Lettering {
	return loadLettering("assets/textbox/font/galmuri/Galmuri7-Subset.ttf", LetteringOptions{
		Size: 8, OtherSize: 16, Sharp: true,
	})
})

// loadNametag returns the box with the name of who is talking.
var loadNametag = memoize(func(name string) Layer {
	text := drawName(name)
	left := loadImage("assets/textbox/nametag_left.png")
	center := loadImage("assets/textbox/nametag_center.png")
	right := loadImage("assets/textbox/nametag_right.png")

	// Some scripts are too tall, so the box grows upwards: its middle row is repeated.
	ink := text.Bounds()
	extra := max(0, 1-ink.Min.Y-nametagBaseline)
	baseline := nametagBaseline + extra
	height := nametagHeight + extra
	width := nametagPadding + ink.Dx() + nametagPadding
	tag := image.NewRGBA(image.Rect(0, 0, width, max(height, baseline+ink.Max.Y)))
	for y := range height {
		row := image.Pt(0, min(y, max(y-extra, nametagHeight/2)))
		for x := range width {
			draw.Draw(tag, image.Rect(x, y, x+1, y+1), center, row, draw.Src)
		}
		draw.Draw(tag, image.Rect(0, y, left.Bounds().Dx(), y+1), left, row, draw.Src)
		draw.Draw(tag, image.Rect(width-right.Bounds().Dx(), y, width, y+1), right, row, draw.Src)
	}
	draw.Draw(tag, ink.Add(image.Pt(nametagPadding-ink.Min.X, baseline)), text, ink.Min, draw.Over)

	x := 1
	if isRTL(name) {
		x = sceneWidth - 1 - width
	}
	return Layer{Image: tag, X: x, Y: nametagY - extra}
})

// drawName returns the image of a name, which is cut if it is too long.
func drawName(name string) *image.RGBA {
	img := nametagLettering().draw(name, color.White, color.Transparent)
	letters := []rune(name)
	for img.Bounds().Dx() > maxNameWidth {
		letters = letters[:min(len(letters)-1, maxNameWidth)] // of a pixel or more
		img = nametagLettering().draw(string(letters)+"...", color.White, color.Transparent)
	}
	return img
}
