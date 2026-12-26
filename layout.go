package main

import (
	"slices"
	"strings"
	"unicode"

	"github.com/go-text/typesetting/bidi"
	"github.com/go-text/typesetting/di"
	shapedfont "github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/language"
	"github.com/go-text/typesetting/shaping"
	"golang.org/x/image/math/fixed"
	unicodebidi "golang.org/x/text/unicode/bidi"
)

// Glyph is something to draw in a line.
type Glyph struct {
	Index  int             // position in the line of the character it belongs to
	Offset fixed.Point26_6 // from the start of the line
	Char   rune            // what to draw, unless it is Shaped: then it is only one of its characters
	Shaped *shapedTypeface // what draws it, or nil if it is not shaped
	ID     shapedfont.GID  // what to draw if it is Shaped
}

// textRun is a part of a line, text[start:end], that is laid out at once.
type textRun struct {
	start, end int
	level      bidi.Level      // odd if it is read from right to left
	shaped     *shapedTypeface // nil if it is not shaped
}

func (r textRun) isRTL() bool {
	return r.level%2 == 1
}

// layout places the characters of a line from left to right. rtl is the
// direction of the paragraph that the line belongs to.
func (f *Font) layout(line string, rtl bool) (glyphs []Glyph, width fixed.Int26_6) {
	text := []rune(line)
	for _, run := range f.visualRuns(text, rtl) {
		if run.shaped != nil {
			glyphs, width = f.layoutShaped(glyphs, width, text, run)
		} else {
			glyphs, width = f.layoutSimple(glyphs, width, text, run)
		}
	}
	return glyphs, width
}

// layoutStyled is like layout, but leaves space for what the bold letters grow.
// The ones that are shaped don't get it, since they may be joined.
func (f *Font) layoutStyled(line string, styles Styles, rtl bool) (glyphs []Glyph, width fixed.Int26_6) {
	glyphs, width = f.layout(line, rtl)
	var grown fixed.Int26_6
	for i, glyph := range glyphs {
		glyphs[i].Offset.X += grown
		if styles.of(glyph.Index)&Bold != 0 && glyph.Shaped == nil {
			grown += fixed.I(boldness(glyph.Char))
		}
	}
	return glyphs, width + grown
}

func (f *Font) layoutSimple(glyphs []Glyph, x fixed.Int26_6, text []rune, run textRun) ([]Glyph, fixed.Int26_6) {
	var previous rune
	for i := range run.end - run.start {
		index := run.start + i
		if run.isRTL() {
			index = run.end - 1 - i
		}
		char := text[index]
		if run.isRTL() {
			char = mirror(char)
		}

		typeface := f.typefaceFor(char)
		if i > 0 && typeface == f.typefaceFor(previous) {
			x += typeface.Kern(previous, char)
		}
		glyphs = append(glyphs, Glyph{Index: index, Offset: fixed.Point26_6{X: x}, Char: char})
		advance, _ := typeface.GlyphAdvance(char)
		x += advance
		previous = char
	}
	return glyphs, x
}

func (f *Font) layoutShaped(glyphs []Glyph, x fixed.Int26_6, text []rune, run textRun) ([]Glyph, fixed.Int26_6) {
	direction := di.DirectionLTR
	if run.isRTL() {
		direction = di.DirectionRTL
	}
	output := f.shaper.Shape(shaping.Input{
		Text:      text,
		RunStart:  run.start,
		RunEnd:    run.end,
		Direction: direction,
		Face:      run.shaped.Face,
		Size:      fixed.I(run.shaped.size),
		Script:    scriptOf(text[run.start:run.end]),
	})
	for _, glyph := range output.Glyphs {
		glyphs = append(glyphs, Glyph{
			Index:  glyph.TextIndex(),
			Offset: fixed.Point26_6{X: x + glyph.XOffset, Y: -glyph.YOffset},
			Char:   text[glyph.TextIndex()],
			Shaped: run.shaped,
			ID:     glyph.GlyphID,
		})
		x += glyph.Advance
	}
	return glyphs, x
}

// visualRuns splits a line into runs, sorted from left to right.
func (f *Font) visualRuns(text []rune, rtl bool) []textRun {
	direction := bidi.LeftToRight
	if rtl {
		direction = bidi.RightToLeft
	}
	var paragraph bidi.Paragraph
	bidiRuns := paragraph.Segment(text, direction)

	// The library joins numbers nested in text from right to left (level 2) with
	// the text from left to right around them (level 0).
	var nested []bool
	if !rtl {
		nested = nestedNumbers(text)
	}

	shapedFor := f.shapedForEach(text)
	var runs []textRun
	for i := range bidiRuns.NumRuns() {
		bidiRun := bidiRuns.Run(i)
		for j := bidiRun.Start; j < bidiRun.End; j++ {
			level := bidiRun.Level
			if !rtl && bidiRun.IsLeftToRight() {
				level = 0
				if nested[j] {
					level = 2
				}
			}
			shaped := shapedFor[j]
			if j == bidiRun.Start || level != runs[len(runs)-1].level || shaped != runs[len(runs)-1].shaped {
				runs = append(runs, textRun{start: j, level: level, shaped: shaped})
			}
			runs[len(runs)-1].end = j + 1
		}
	}

	// Runs are sorted as they are read. As the Unicode bidirectional algorithm
	// says (rule L2), what is nested the most is reversed first.
	for level := bidi.Level(2); level > 0; level-- {
		for i := 0; i < len(runs); i++ {
			start := i
			for i < len(runs) && runs[i].level >= level {
				i++
			}
			slices.Reverse(runs[start:i])
		}
	}
	return runs
}

// nestedNumbers tells which characters of a line, in a paragraph from left to
// right, belong to a number that is part of text from right to left: the ones
// after a Hebrew or Arabic letter, and the ones with Arabic digits. It follows
// the rules W1 to W7 of the Unicode bidirectional algorithm.
func nestedNumbers(text []rune) []bool {
	nested := make([]bool, len(text))
	classes := make([]unicodebidi.Class, len(text))
	letter := unicodebidi.L    // class of the last letter
	symbols := 0               // how many symbols, like "$", come right before
	afterHebrewNumber := false // whether a symbol, like "%", would belong to it
	for i, char := range text {
		properties, _ := unicodebidi.LookupRune(char)
		classes[i] = properties.Class()

		switch classes[i] {
		case unicodebidi.L, unicodebidi.R, unicodebidi.AL:
			letter = classes[i]
		case unicodebidi.AN:
			nested[i] = true
		case unicodebidi.EN:
			nested[i] = letter != unicodebidi.L
			if letter == unicodebidi.R {
				for j := i - symbols; j < i; j++ {
					nested[j] = true
				}
			}
		case unicodebidi.ET:
			nested[i] = afterHebrewNumber
			symbols++
			continue
		}
		symbols = 0
		afterHebrewNumber = classes[i] == unicodebidi.EN && letter == unicodebidi.R
	}

	for i := 1; i < len(text)-1; i++ {
		if classes[i] == unicodebidi.CS || classes[i] == unicodebidi.ES {
			nested[i] = nested[i-1] && nested[i+1]
		}
	}
	return nested
}

// scriptOf returns the script of the first character that has one, since some
// punctuation is shared.
func scriptOf(text []rune) language.Script {
	for _, char := range text {
		if script := language.LookupScript(char); script != language.Common && script != language.Inherited {
			return script
		}
	}
	return language.Common
}

// mirror returns the character that looks like char reflected, which is used in
// text from right to left: what is written "(" closes there.
func mirror(char rune) rune {
	const pairs = "()[]{}<>«»‹›"
	chars := []rune(pairs)
	if i := slices.Index(chars, char); i >= 0 {
		return chars[i^1]
	}
	return char
}

// isRTL tells whether most words of a paragraph are read from right to left, or
// the first one if there are as many of each. Unicode suggests using only the
// first letter, but here it often belongs to a name in another script.
func isRTL(paragraph string) bool {
	first, balance := 0, 0
	for word := range strings.FieldsSeq(paragraph) {
		letter := strings.IndexFunc(word, unicode.IsLetter)
		if letter < 0 {
			continue
		}
		direction := -1
		properties, _ := unicodebidi.LookupString(word[letter:])
		if class := properties.Class(); class == unicodebidi.R || class == unicodebidi.AL {
			direction = 1
		}
		if first == 0 {
			first = direction
		}
		balance += direction
	}
	return balance > 0 || balance == 0 && first > 0
}
