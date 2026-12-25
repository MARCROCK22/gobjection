package main

import (
	"image"
	"log"
	"os"
	"strings"
	"sync"
	"unicode"

	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
	"golang.org/x/text/unicode/norm"
)

// textFont is the font of the textbox. It is not safe for concurrent use.
var textFont = sync.OnceValue(func() *Font {
	return &Font{
		typeface: loadTypeface("assets/textbox/font/igiari-cyrillic/igiari-cyrillic.ttf", 30),
		// At this size, each dot of the font takes 2x2 pixels, like the sprites.
		world: loadTypeface("assets/textbox/font/igiari/Galmuri11.ttf", 32),
	}
})

// Font is a font.Face that uses another typeface for the scripts that the main
// one lacks.
type Font struct {
	typeface          // the main one
	world    typeface // for Japanese, Korean and Greek
}

type typeface struct {
	font.Face
	glyphs *truetype.Font
}

func loadTypeface(path string, size float64) typeface {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Panicf("failed to read font from path %s: %v", path, err)
	}
	glyphs, err := truetype.Parse(data)
	if err != nil {
		log.Panicf("failed to parse font from path %s: %v", path, err)
	}
	return typeface{Face: truetype.NewFace(glyphs, &truetype.Options{Size: size}), glyphs: glyphs}
}

func (t typeface) has(char rune) bool {
	return t.glyphs.Index(char) != 0
}

// typefaceFor returns the typeface that draws char. The main one has a few
// Greek and Japanese characters, but they are not used because the words would
// mix both typefaces.
func (f *Font) typefaceFor(char rune) typeface {
	foreign := isCJK(char) || unicode.In(char, unicode.Greek, unicode.Hangul)
	if f.world.has(char) && (foreign || !f.typeface.has(char)) {
		return f.world
	}
	return f.typeface
}

func (f *Font) Glyph(dot fixed.Point26_6, char rune) (image.Rectangle, image.Image, image.Point, fixed.Int26_6, bool) {
	return f.typefaceFor(char).Glyph(dot, char)
}

func (f *Font) GlyphBounds(char rune) (fixed.Rectangle26_6, fixed.Int26_6, bool) {
	return f.typefaceFor(char).GlyphBounds(char)
}

func (f *Font) GlyphAdvance(char rune) (fixed.Int26_6, bool) {
	return f.typefaceFor(char).GlyphAdvance(char)
}

func (f *Font) Kern(left, right rune) fixed.Int26_6 {
	typeface := f.typefaceFor(left)
	if typeface != f.typefaceFor(right) {
		return 0
	}
	return typeface.Kern(left, right)
}

// drawable removes what would be drawn as an empty box, such as emojis and
// invisible characters. Letters and numbers missing from the font are kept, so
// that it is noticeable that some text cannot be read.
func (f *Font) drawable(text string) string {
	// NFC joins letters with their accents, which the font only has together.
	return strings.Map(func(char rune) rune {
		if f.typefaceFor(char).has(char) || unicode.IsSpace(char) || unicode.In(char, unicode.L, unicode.N) {
			return char
		}
		return -1
	}, norm.NFC.String(text))
}

// isCJK tells whether char is a kanji, a kana or their punctuation, which are
// written without spaces.
func isCJK(char rune) bool {
	return '\u3000' <= char && char <= '\u30ff' || // punctuation, hiragana and katakana
		'\uff00' <= char && char <= '\uffef' || // full-width forms
		unicode.Is(unicode.Han, char)
}
