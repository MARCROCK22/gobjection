package main

import (
	"bytes"
	"image"
	"log"
	"math"
	"os"
	"strings"
	"sync"
	"unicode"

	shapedfont "github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/shaping"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
	"golang.org/x/text/unicode/norm"
)

// These sizes make each dot of the fonts take 2x2 pixels, like the sprites.
const (
	fontDot = 2

	worldSize  = 32
	shapedSize = 32
)

// textFont is the font of the textbox. It is not safe for concurrent use.
var textFont = sync.OnceValue(func() *Font {
	return &Font{
		main:   loadTypeface("assets/textbox/font/igiari-cyrillic/igiari-cyrillic.ttf", 30),
		world:  loadTypeface("assets/textbox/font/galmuri/Galmuri11.ttf", worldSize),
		shaped: loadShapedTypeface("assets/textbox/font/unifont/unifont.otf"),

		shapedMasks: make(map[shapedfont.GID]*image.Alpha),
	}
})

// Font draws each script with the typeface that suits it.
type Font struct {
	main   typeface
	world  typeface         // for Japanese, Korean and Greek
	shaped *shapedfont.Face // for the characters that isShaped

	shaper      shaping.HarfbuzzShaper
	shapedMasks map[shapedfont.GID]*image.Alpha // cache of shapedMask
}

// shapedScripts are the blocks of Hebrew, Arabic and Thai. How their characters
// look and where they go depends on the ones next to them.
var shapedScripts = &unicode.RangeTable{
	R16: []unicode.Range16{
		{Lo: 0x0590, Hi: 0x06ff, Stride: 1}, // Hebrew and Arabic
		{Lo: 0x0750, Hi: 0x077f, Stride: 1}, // more Arabic
		{Lo: 0x0e00, Hi: 0x0e7f, Stride: 1}, // Thai
		{Lo: 0x200c, Hi: 0x200c, Stride: 1}, // separates letters in Persian
		{Lo: 0xfb1d, Hi: 0xfdff, Stride: 1}, // Hebrew and Arabic ligatures
		{Lo: 0xfe70, Hi: 0xfefc, Stride: 1}, // Arabic letters with a fixed shape
	},
}

type typeface struct {
	font.Face
	glyphs *truetype.Font
}

func loadTypeface(path string, size float64) typeface {
	glyphs, err := truetype.Parse(readFont(path))
	if err != nil {
		log.Panicf("failed to parse font from path %s: %v", path, err)
	}
	return typeface{Face: truetype.NewFace(glyphs, &truetype.Options{Size: size}), glyphs: glyphs}
}

func loadShapedTypeface(path string) *shapedfont.Face {
	face, err := shapedfont.ParseTTF(bytes.NewReader(readFont(path)))
	if err != nil {
		log.Panicf("failed to parse font from path %s: %v", path, err)
	}
	return face
}

func readFont(path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Panicf("failed to read font from path %s: %v", path, err)
	}
	return data
}

func (t typeface) has(char rune) bool {
	return t.glyphs.Index(char) != 0
}

// typefaceFor returns the typeface of a character that is not shaped.
// The main one has a few Greek and Japanese characters, but they are not used
// because the words would mix both typefaces.
func (f *Font) typefaceFor(char rune) typeface {
	foreign := isCJK(char) || unicode.In(char, unicode.Greek, unicode.Hangul)
	if f.world.has(char) && (foreign || !f.main.has(char)) {
		return f.world
	}
	return f.main
}

// isShaped tells whether the shaped typeface draws a character. Besides the ones
// in shapedScripts, it draws the Chinese ones that are not used in Japanese.
func (f *Font) isShaped(char rune) bool {
	return unicode.Is(shapedScripts, char) || unicode.Is(unicode.Han, char) && !f.world.has(char)
}

func (f *Font) has(char rune) bool {
	if f.isShaped(char) {
		_, ok := f.shaped.NominalGlyph(char)
		return ok
	}
	return f.typefaceFor(char).has(char)
}

// drawable removes what would be drawn as an empty box, such as emojis and
// invisible characters. Letters and numbers missing from the font are kept, so
// that it is noticeable that some text cannot be read.
func (f *Font) drawable(text string) string {
	return strings.Map(func(char rune) rune {
		if f.canDraw(char) {
			return char
		}
		return -1
	}, joinAccents(text))
}

func (f *Font) canDraw(char rune) bool {
	return f.has(char) || unicode.IsSpace(char) || unicode.In(char, unicode.L, unicode.N)
}

// joinAccents joins letters with their accents, which the font only has together.
func joinAccents(text string) string {
	return norm.NFC.String(text)
}

// draw draws a glyph of a line that starts at origin.
func (f *Font) draw(dst draw.Image, origin fixed.Point26_6, glyph Glyph, style Style) {
	position, mask, maskPoint := f.glyphMask(origin.Add(glyph.Offset), glyph)
	drawAt := func(x int) {
		if style&Italic == 0 {
			draw.DrawMask(dst, position.Add(image.Pt(x, 0)), style.color(), image.Point{}, mask, maskPoint, draw.Over)
			return
		}
		for y := range position.Dy() {
			row := image.Rect(position.Min.X, position.Min.Y+y, position.Max.X, position.Min.Y+y+1)
			slant := slantOf(origin.Y.Round() - 1 - row.Min.Y)
			draw.DrawMask(dst, row.Add(image.Pt(x+slant, 0)), style.color(), image.Point{}, mask, maskPoint.Add(image.Pt(0, y)), draw.Over)
		}
	}
	drawAt(0)
	if style&Bold != 0 {
		drawAt(boldness(glyph.Char))
	}
}

// boldness returns how much thicker the lines of a bold character are. The ones
// with many lines would be a blot if they got a whole dot.
func boldness(char rune) int {
	if isCJK(char) || unicode.In(char, unicode.Hangul, unicode.Thai) {
		return fontDot / 2
	}
	return fontDot
}

// slantOf returns how far to the right the pixels of an italic letter go, given
// their height over the line. They move by whole dots, and so do the rows.
func slantOf(height int) int {
	const dotsPerStep = 3
	return fontDot * int(math.Floor(float64(height)/(dotsPerStep*fontDot)))
}

// glyphMask returns the shape of a glyph and where to draw it.
func (f *Font) glyphMask(dot fixed.Point26_6, glyph Glyph) (position image.Rectangle, mask image.Image, maskPoint image.Point) {
	if glyph.Shaped {
		mask := f.shapedMask(glyph.ID)
		// Whole pixels keep the dots of the font sharp.
		return mask.Bounds().Add(image.Pt(dot.X.Round(), dot.Y.Round())), mask, mask.Bounds().Min
	}
	position, mask, maskPoint, _, _ = f.typefaceFor(glyph.Char).Glyph(dot, glyph.Char)
	return position, mask, maskPoint
}

// shapedMask returns the shape of a glyph of the shaped typeface, with its dot
// at (0, 0).
func (f *Font) shapedMask(id shapedfont.GID) *image.Alpha {
	if mask, ok := f.shapedMasks[id]; ok {
		return mask
	}

	const margin = 2 * shapedSize // enough for any glyph in any direction
	mask := image.NewAlpha(image.Rect(-margin, -margin, margin, margin))
	f.shapedMasks[id] = mask
	outline, ok := f.shaped.GlyphData(id).(shapedfont.GlyphOutline)
	if !ok {
		return mask
	}

	scale := shapedSize / float32(f.shaped.Upem())
	point := func(p opentype.SegmentPoint) (x, y float32) {
		return margin + p.X*scale, margin - p.Y*scale
	}
	raster := vector.NewRasterizer(2*margin, 2*margin)
	for _, segment := range outline.Segments {
		x1, y1 := point(segment.Args[0])
		x2, y2 := point(segment.Args[1])
		x3, y3 := point(segment.Args[2])
		switch segment.Op {
		case opentype.SegmentOpMoveTo:
			raster.ClosePath()
			raster.MoveTo(x1, y1)
		case opentype.SegmentOpLineTo:
			raster.LineTo(x1, y1)
		case opentype.SegmentOpQuadTo:
			raster.QuadTo(x1, y1, x2, y2)
		case opentype.SegmentOpCubeTo:
			raster.CubeTo(x1, y1, x2, y2, x3, y3)
		}
	}
	raster.ClosePath()
	raster.Draw(mask, mask.Bounds(), image.Opaque, image.Point{})
	return mask
}

// isCJK tells whether char is a kanji, a kana or their punctuation, which are
// written without spaces.
func isCJK(char rune) bool {
	return '\u3000' <= char && char <= '\u30ff' || // punctuation, hiragana and katakana
		'\uff00' <= char && char <= '\uffef' || // full-width forms
		unicode.Is(unicode.Han, char)
}
