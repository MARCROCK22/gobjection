package main

import (
	"image"
	"image/color"
	"log"
	"strings"
	"sync"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// singleLine prepares a text that is not for the textbox.
func singleLine(text string) string {
	return strings.Join(strings.Fields(textFont().drawable(text)), " ")
}

// Lettering is the look of the texts that are not in the textbox. They are part
// of the scene, so they are drawn at its size.
type Lettering struct {
	font *opentype.Font
	face font.Face
	LetteringOptions
}

type LetteringOptions struct {
	Size      float64
	OtherSize float64 // of otherFont, used if there are missing characters
	Border    int     // width in pixels
	Sharp     bool    // whether the edges are not smooth
}

func loadLettering(path string, options LetteringOptions) *Lettering {
	parsed, err := opentype.Parse(readFont(path))
	if err != nil {
		log.Panicf("failed to parse font from path %s: %v", path, err)
	}
	face, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: options.Size, DPI: 72})
	if err != nil {
		log.Panicf("failed to load font from path %s: %v", path, err)
	}
	return &Lettering{font: parsed, face: face, LetteringOptions: options}
}

// has tells whether the font has every character of text.
func (l *Lettering) has(text string) bool {
	for _, char := range text {
		if index, err := l.font.GlyphIndex(nil, char); err != nil || index == 0 {
			return false
		}
	}
	return true
}

func (l *Lettering) advance(char rune) fixed.Int26_6 {
	advance, _ := l.face.GlyphAdvance(char)
	return advance
}

// draw returns the image of a text, where (0, 0) is the start of its baseline.
func (l *Lettering) draw(text string, fill, border color.Color) *image.RGBA {
	mask := l.mask(text)
	if l.Sharp {
		for i, alpha := range mask.Pix {
			mask.Pix[i] = alpha >> 7 * 0xff
		}
	}

	img := image.NewRGBA(mask.Bounds().Inset(-l.Border))
	stamp := func(x, y int, color color.Color) {
		position := mask.Bounds().Add(image.Pt(x, y))
		draw.DrawMask(img, position, image.NewUniform(color), image.Point{}, mask, mask.Bounds().Min, draw.Over)
	}
	for y := -l.Border; y <= l.Border; y++ {
		for x := -l.Border; x <= l.Border; x++ {
			if x*x+y*y <= l.Border*(l.Border+1) { // a circle
				stamp(x, y, border)
			}
		}
	}
	stamp(0, 0, fill)
	return img
}

// mask returns the shape of a text. If the font does not have some character,
// the whole text uses otherFont.
func (l *Lettering) mask(text string) *image.Alpha {
	if !l.has(text) {
		return otherFont().mask(text, l.OtherSize)
	}
	margin := int(l.Size)
	width := font.MeasureString(l.face, text).Ceil()
	mask := image.NewAlpha(image.Rect(-margin, -2*margin, 2*width+margin, margin))
	drawer := font.Drawer{Dst: mask, Src: image.Opaque, Face: l.face}
	for _, char := range text {
		drawer.DrawString(string(char))
		if l.Sharp {
			drawer.Dot.X = fixed.I(drawer.Dot.X.Round()) // where the dots of the font fit
		}
	}
	return inkOf(mask)
}

// otherFont is the font of the textbox, but drawing with the same typeface all
// the scripts that do not need to be shaped.
var otherFont = sync.OnceValue(func() *Font {
	font := textFont()
	return &Font{main: font.world, world: font.world, shaped: font.shaped, shapedMasks: font.shapedMasks}
})

// mask returns the shape of a line of text drawn at another size.
func (f *Font) mask(line string, size float64) *image.Alpha {
	const (
		em  = shapedSize
		dot = 2 // pixels that each dot of the typefaces takes at that size
	)
	glyphs, width := f.layout(line, isRTL(line))
	full := image.NewAlpha(image.Rect(-em, -2*em, (width.Ceil()/em+2)*em, em))
	for _, glyph := range glyphs {
		// Dots have to fit in the ones that are left when making it smaller.
		glyph.Offset.X = fixed.I(glyph.Offset.X.Round() / dot * dot)
		f.draw(full, fixed.Point26_6{}, glyph)
	}

	// The size of full is a multiple of em so that the scale is exact.
	scaled := func(x int) int { return int(float64(x/em) * size) }
	bounds := full.Bounds()
	mask := image.NewAlpha(image.Rect(scaled(bounds.Min.X), scaled(bounds.Min.Y), scaled(bounds.Max.X), scaled(bounds.Max.Y)))
	draw.ApproxBiLinear.Scale(mask, mask.Bounds(), full, bounds, draw.Src, nil)
	return inkOf(mask)
}

// inkOf returns the part of a mask that is not empty.
func inkOf(mask *image.Alpha) *image.Alpha {
	var ink image.Rectangle
	for y := mask.Rect.Min.Y; y < mask.Rect.Max.Y; y++ {
		for x := mask.Rect.Min.X; x < mask.Rect.Max.X; x++ {
			if mask.AlphaAt(x, y).A > 0 {
				ink = ink.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return mask.SubImage(ink).(*image.Alpha)
}

const (
	testimonySquish   = 0.65 // the letters are this much narrower
	testimonyMaxWidth = 200
)

var testimonyLettering = sync.OnceValue(func() *Lettering {
	return loadLettering("assets/testimony_indicator/D-DINCondensed-Bold.ttf", LetteringOptions{
		Size: 32, OtherSize: 32, Border: 2, Sharp: true,
	})
})

func drawTestimony(text string) image.Image {
	green := color.RGBA{G: 192, B: 56, A: 255}
	full := testimonyLettering().draw(text, color.White, green)
	width := min(testimonyMaxWidth, int(float64(full.Bounds().Dx())*testimonySquish))
	squished := image.NewRGBA(image.Rect(0, 0, width, full.Bounds().Dy()))
	draw.NearestNeighbor.Scale(squished, squished.Bounds(), full, full.Bounds(), draw.Src, nil)
	return squished
}

const verdictMaxWidth = 230

var verdictLettering = sync.OnceValue(func() *Lettering {
	return loadLettering("assets/verdict/NotoSerifJP-Black.otf", LetteringOptions{
		Size: 66, OtherSize: 64, Border: 5,
	})
})

// Verdict is a big text that appears little by little.
type Verdict struct {
	letters []verdictLetter
	slams   []int // how many letters there are after each time that some appear
}

type verdictLetter struct {
	image *image.RGBA
	place image.Rectangle // in the scene
}

// newVerdict prepares a verdict. The letters appear one by one if it is guilty,
// and by words if it is not.
func newVerdict(text string, guilty bool) Verdict {
	var fill, border color.Color = color.White, color.Black
	if guilty {
		fill, border = border, fill
	}
	lettering := verdictLettering()

	var verdict Verdict
	var x fixed.Int26_6
	add := func(letters string) {
		img := lettering.draw(letters, fill, border)
		place := img.Bounds().Add(image.Pt(x.Round(), 0))
		verdict.letters = append(verdict.letters, verdictLetter{image: img, place: place})
	}
	slam := func() {
		verdict.slams = append(verdict.slams, len(verdict.letters))
	}

	if !lettering.has(text) {
		add(text) // not every language can be separated
		slam()
		verdict.center()
		return verdict
	}
	for word := range strings.FieldsSeq(text) {
		for _, char := range word {
			add(string(char))
			x += lettering.advance(char)
			if guilty {
				slam()
			}
		}
		x += lettering.advance(' ')
		if !guilty {
			slam()
		}
	}
	verdict.center()
	return verdict
}

// center moves the letters to the middle of the scene, making them narrower if
// they do not fit.
func (v *Verdict) center() {
	var all image.Rectangle
	for _, letter := range v.letters {
		all = all.Union(letter.place)
	}
	squish := min(1, float64(verdictMaxWidth)/float64(all.Dx()))
	left := (sceneWidth - float64(all.Dx())*squish) / 2
	top := (sceneHeight - all.Dy()) / 2
	for i := range v.letters {
		place := &v.letters[i].place
		place.Min.X = int(left + float64(place.Min.X-all.Min.X)*squish)
		place.Max.X = int(left + float64(place.Max.X-all.Min.X)*squish)
		*place = place.Add(image.Pt(0, top-all.Min.Y))
	}
}

// draw returns the first letters of the verdict, as big as the scene. Those
// after the first settled ones are still getting to their place, so they are
// drawn scale times bigger.
func (v *Verdict) draw(settled, visible int, scale float64) image.Image {
	var moving image.Rectangle
	for _, letter := range v.letters[settled:visible] {
		moving = moving.Union(letter.place)
	}
	center := moving.Min.Add(moving.Max).Div(2)
	grow := func(p image.Point) image.Point {
		x, y := float64(p.X-center.X)*scale, float64(p.Y-center.Y)*scale
		return center.Add(image.Pt(int(x), int(y)))
	}

	img := image.NewRGBA(image.Rect(0, 0, sceneWidth, sceneHeight))
	for i, letter := range v.letters[:visible] {
		place := letter.place
		if i >= settled {
			place = image.Rectangle{Min: grow(place.Min), Max: grow(place.Max)}
		}
		draw.ApproxBiLinear.Scale(img, place, letter.image, letter.image.Bounds(), draw.Over, nil)
	}
	return img
}
