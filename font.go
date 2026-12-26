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

	worldSize   = 32
	unifontSize = 32
	notoSize    = 26 // it doesn't have dots, but its letters are as tall as the others
)

// textFont is the font of the textbox. It is not safe for concurrent use.
var textFont = sync.OnceValue(func() *Font {
	return &Font{
		main:    loadTypeface("assets/textbox/font/igiari-cyrillic/igiari-cyrillic.ttf", 30),
		world:   loadTypeface("assets/textbox/font/galmuri/Galmuri11.ttf", worldSize),
		unifont: loadShapedTypeface("assets/textbox/font/unifont/unifont.otf", unifontSize),
	}
})

// Font draws each script with the typeface that suits it.
type Font struct {
	main    typeface
	world   typeface        // for Japanese, Korean and Greek
	unifont *shapedTypeface // for unifontScripts and what no other typeface has

	shaper shaping.HarfbuzzShaper
}

// unifontScripts are the blocks of Hebrew, Arabic and Thai. How their characters
// look and where they go depends on the ones next to them.
var unifontScripts = &unicode.RangeTable{
	R16: []unicode.Range16{
		{Lo: 0x0590, Hi: 0x06ff, Stride: 1}, // Hebrew and Arabic
		{Lo: 0x0750, Hi: 0x077f, Stride: 1}, // more Arabic
		{Lo: 0x0e00, Hi: 0x0e7f, Stride: 1}, // Thai
		{Lo: 0x200c, Hi: 0x200c, Stride: 1}, // separates letters in Persian
		{Lo: 0xfb1d, Hi: 0xfdff, Stride: 1}, // Hebrew and Arabic ligatures
		{Lo: 0xfe70, Hi: 0xfefc, Stride: 1}, // Arabic letters with a fixed shape
	},
}

// notoScripts are the scripts whose letters are joined in ways that Unifont does
// not know. The names are the ones of their typefaces.
var notoScripts = []string{
	"Devanagari", "Bengali", "Gurmukhi", "Gujarati", "Oriya", "Tamil", "Telugu", "Kannada", "Malayalam",
	"Sinhala", "Khmer", "Myanmar",
}

// notoFor returns the typeface of a character of notoScripts, or nil. Most videos
// don't need any, so each one is loaded when it is.
func notoFor(char rune) *shapedTypeface {
	if char < 0x0900 { // where the first one starts
		return nil
	}
	for _, script := range notoScripts {
		if unicode.Is(unicode.Scripts[script], char) {
			return loadNoto(script)
		}
	}
	return nil
}

var loadNoto = memoize(func(script string) *shapedTypeface {
	return loadShapedTypeface("assets/textbox/font/noto/NotoSans"+script+"-Regular.ttf", notoSize)
})

type typeface struct {
	font.Face
	glyphs *truetype.Font
}

// shapedTypeface is a typeface whose characters depend on the ones next to them.
type shapedTypeface struct {
	*shapedfont.Face
	size  int
	masks map[shapedfont.GID]*image.Alpha // cache of mask
}

func loadTypeface(path string, size float64) typeface {
	glyphs, err := truetype.Parse(readFont(path))
	if err != nil {
		log.Panicf("failed to parse font from path %s: %v", path, err)
	}
	return typeface{Face: truetype.NewFace(glyphs, &truetype.Options{Size: size}), glyphs: glyphs}
}

func loadShapedTypeface(path string, size int) *shapedTypeface {
	face, err := shapedfont.ParseTTF(bytes.NewReader(readFont(path)))
	if err != nil {
		log.Panicf("failed to parse font from path %s: %v", path, err)
	}
	return &shapedTypeface{Face: face, size: size, masks: make(map[shapedfont.GID]*image.Alpha)}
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

func (t *shapedTypeface) has(char rune) bool {
	_, ok := t.NominalGlyph(char)
	return ok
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

// shapedFor returns the typeface of a character that is shaped, or nil if it is
// not. Besides unifontScripts, Unifont draws what no other typeface has, such as
// the Chinese characters that are not used in Japanese.
func (f *Font) shapedFor(char rune) *shapedTypeface {
	if unicode.Is(unifontScripts, char) {
		return f.unifont
	}
	if noto := notoFor(char); noto != nil && noto.has(char) {
		return noto
	}
	if !f.main.has(char) && !f.world.has(char) && isWriting(char) && f.unifont.has(char) {
		return f.unifont
	}
	return nil
}

// isWriting tells whether a character is used to write, unlike emojis, whose
// parts may be marks.
func isWriting(char rune) bool {
	return unicode.In(char, unicode.L, unicode.M, unicode.N, unicode.P, unicode.Sc) &&
		!unicode.In(char, unicode.Me, unicode.Variation_Selector)
}

func (f *Font) has(char rune) bool {
	if shaped := f.shapedFor(char); shaped != nil {
		return shaped.has(char)
	}
	return f.typefaceFor(char).has(char)
}

// shapedForEach returns the typeface of each character of a line, or nil for the
// ones that are not shaped. A letter and its marks always have the same one.
func (f *Font) shapedForEach(text []rune) []*shapedTypeface {
	typefaces := make([]*shapedTypeface, len(text))
	letter := 0
	for i, char := range text {
		typefaces[i] = f.shapedFor(char)
		if i == 0 || !unicode.IsMark(char) && char != joiner {
			letter = i
			continue
		}
		if own := typefaces[i]; typefaces[letter] == nil && own != nil && own.has(text[letter]) {
			for j := letter; j < i; j++ {
				typefaces[j] = own
			}
		} else if shared := typefaces[letter]; shared != nil && shared.has(char) {
			typefaces[i] = shared
		}
	}
	return typefaces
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
	return char == joiner || f.has(char) || unicode.IsSpace(char) || unicode.In(char, unicode.L, unicode.N)
}

// joiner is an invisible character that joins two letters, which some words of
// notoScripts need. It joins emojis too.
const joiner = '\u200d'

// joinAccents joins letters with their accents, which the font only has together,
// and removes the joiners that are not in a word.
func joinAccents(text string) string {
	var previous rune
	return strings.Map(func(char rune) rune {
		if char == joiner && notoFor(previous) == nil {
			return -1
		}
		previous = char
		return char
	}, norm.NFC.String(text))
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
	if glyph.Shaped != nil {
		mask := glyph.Shaped.mask(glyph.ID)
		// Whole pixels keep the dots of the font sharp.
		return mask.Bounds().Add(image.Pt(dot.X.Round(), dot.Y.Round())), mask, mask.Bounds().Min
	}
	position, mask, maskPoint, _, _ = f.typefaceFor(glyph.Char).Glyph(dot, glyph.Char)
	return position, mask, maskPoint
}

// mask returns the shape of a glyph, with its dot at (0, 0).
func (t *shapedTypeface) mask(id shapedfont.GID) *image.Alpha {
	if mask, ok := t.masks[id]; ok {
		return mask
	}

	margin := 4 * t.size // enough for any glyph in any direction
	mask := image.NewAlpha(image.Rect(-margin, -margin, margin, margin))
	t.masks[id] = mask
	outline, ok := t.GlyphData(id).(shapedfont.GlyphOutline)
	if !ok {
		return mask
	}

	scale := float32(t.size) / float32(t.Upem())
	point := func(p opentype.SegmentPoint) (x, y float32) {
		return float32(margin) + p.X*scale, float32(margin) - p.Y*scale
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
