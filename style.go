package main

import (
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/image/math/fixed"
)

// Style is how a character of the textbox looks and moves.
type Style uint8

const (
	Bold Style = 1 << iota
	Italic
	Wave  // goes up and down
	Shake // trembles
	Key   // something important
	Quote // what someone else said
)

const moving = Wave | Shake

const (
	waveHeight  = 4   // pixels up and down
	waveMs      = 900 // how long a letter takes to go up and down
	waveLetters = 10  // from the top of a wave to the next one

	shakeMs = 110 // how long a letter stays in the same place
)

var (
	white = image.NewUniform(color.White)
	key   = image.NewUniform(color.RGBA{R: 0xf0, G: 0x70, B: 0x38, A: 0xff})
	quote = image.NewUniform(color.RGBA{R: 0x68, G: 0xc0, B: 0xf0, A: 0xff})
)

func (s Style) color() image.Image {
	switch {
	case s&Key != 0:
		return key
	case s&Quote != 0:
		return quote
	}
	return white
}

// offset returns how far a letter is from its place.
func (s Style) offset(letter int, elapsedMs float64) fixed.Point26_6 {
	var x, y int
	if s&Wave != 0 {
		turns := elapsedMs/waveMs - float64(letter)/waveLetters
		y += int(math.Round(waveHeight * math.Sin(2*math.Pi*turns)))
	}
	if s&Shake != 0 {
		// Equal frames are drawn the same.
		random := rand.New(rand.NewPCG(uint64(elapsedMs/shakeMs), uint64(letter)))
		x += random.IntN(3) - 1
		y += random.IntN(5) - 2
	}
	return fixed.P(x, y)
}

// movingTogether returns, for each character of a line, the first one of those
// that move along with it: the marks go with their letter, and the letters of
// Arabic are joined.
func movingTogether(line []rune) []int {
	first := make([]int, len(line))
	for i, char := range line {
		first[i] = i
		if i > 0 && (unicode.IsMark(char) || unicode.Is(unicode.Arabic, char) && unicode.Is(unicode.Arabic, line[i-1])) {
			first[i] = first[i-1]
		}
	}
	return first
}

// Styles has the Style of each character of a text, one per byte. It is empty if
// none of them has any.
type Styles string

func (s Styles) of(char int) Style {
	if s == "" {
		return 0
	}
	return Style(s[char])
}

// move tells whether some of the text moves.
func (s Styles) move() bool {
	return strings.ContainsFunc(string(s), func(style rune) bool { return Style(style)&moving != 0 })
}

// takeStyles returns the styles of a text, given the ones of the visible
// characters from there on, and the ones that are left for what follows.
func takeStyles(text string, letters []Style) (styles Styles, left []Style) {
	var taken []byte
	var all Style
	for _, char := range text {
		var style Style
		if isVisible(char) {
			style, letters = letters[0], letters[1:]
		}
		taken = append(taken, byte(style))
		all |= style
	}
	if all == 0 {
		return "", letters
	}
	return Styles(taken), letters
}

func isVisible(char rune) bool {
	return !unicode.IsSpace(char) && char != wordBreak
}

// StyledText is a text with the style of each of its characters.
type StyledText struct {
	chars  []rune
	styles []Style
}

func (t *StyledText) add(style Style, chars ...rune) {
	t.chars = append(t.chars, chars...)
	t.styles = append(t.styles, slices.Repeat([]Style{style}, len(chars))...)
}

// parseStyles returns a paragraph with the style that its marks say, and
// without them.
func parseStyles(paragraph string) StyledText {
	return parseQuotes(paragraph).parseMarks()
}

// withoutMarks returns what is read of a text.
func withoutMarks(content string) string {
	paragraphs := blankLines.Split(content, -1)
	for i, paragraph := range paragraphs {
		paragraphs[i] = string(parseStyles(paragraph).chars)
	}
	return strings.Join(paragraphs, "\n\n")
}

// parseQuotes finds the lines that start with ">".
func parseQuotes(paragraph string) StyledText {
	var text StyledText
	var previous Style
	for i, line := range strings.Split(paragraph, "\n") {
		var style Style
		rest, ok := strings.CutPrefix(strings.TrimSpace(line), ">")
		if ok && (rest == "" || strings.HasPrefix(rest, " ")) {
			line, style = rest, Quote
		}
		if i > 0 {
			text.add(style&previous, '\n') // the lines of a quote are together
		}
		text.add(style, []rune(line)...)
		previous = style
	}
	return text
}

// marks are what is written on both sides of a text to give it a style.
// Besides, "***" is both "**" and "*".
var marks = map[string]Style{"**": Bold, "*": Italic, "~": Wave, "^": Shake, "==": Key}

// styleMark is chars[start:end] of a text, which is one of the marks.
type styleMark struct {
	style      Style
	start, end int
}

// parseMarks applies the marks that come in pairs. The others are left as they
// are, as well as the ones after a "\".
func (t StyledText) parseMarks() StyledText {
	styles := slices.Clone(t.styles)
	removed := make([]bool, len(t.chars))
	open := make(map[Style]styleMark)
	for start, end := 0, 0; start < len(t.chars); start = end {
		if isEscape(t.chars[start:]) {
			removed[start] = true
			end = start + 2
			continue
		}
		end = start + 1
		for end < len(t.chars) && t.chars[end] == t.chars[start] {
			end++
		}
		opens, closes := t.sidesOf(start, end)
		for _, mark := range marksIn(t.chars, start, end) {
			first, isOpen := open[mark.style]
			switch {
			case isOpen && closes && hasContent(t.chars[first.end:mark.start]):
				for i := first.end; i < mark.start; i++ {
					styles[i] |= mark.style
				}
				for _, pair := range []styleMark{first, mark} {
					for i := pair.start; i < pair.end; i++ {
						removed[i] = true
					}
				}
				delete(open, mark.style)
			case opens:
				open[mark.style] = mark
			}
		}
	}

	var text StyledText
	for i, char := range t.chars {
		if !removed[i] {
			text.add(styles[i], char)
		}
	}
	return text
}

// isEscape tells whether a text starts with a "\" that is only there so that
// what follows is not a mark.
func isEscape(text []rune) bool {
	return len(text) > 1 && text[0] == '\\' && strings.ContainsRune("*~^=>", text[1])
}

// marksIn returns the marks that chars[start:end], a character that is repeated,
// stands for.
func marksIn(chars []rune, start, end int) []styleMark {
	run := string(chars[start:end])
	if run == "***" {
		return []styleMark{{Bold, start, start + 2}, {Italic, start + 2, end}}
	}
	if style, ok := marks[run]; ok {
		return []styleMark{{style, start, end}}
	}
	return nil
}

// sidesOf tells whether a mark can be the one before a text and the one after
// it. They have to be right next to it. Unless they are asterisks, they can't
// be inside of a word, since they are also used for other things: "10~20".
func (t StyledText) sidesOf(start, end int) (opens, closes bool) {
	previous, next := ' ', ' '
	if start > 0 {
		previous = t.chars[start-1]
	}
	if end < len(t.chars) {
		next = t.chars[end]
	}
	opens, closes = !unicode.IsSpace(next), !unicode.IsSpace(previous)
	if t.chars[start] == '*' {
		isProduct := unicode.IsDigit(previous) && unicode.IsDigit(next)
		return opens && !isProduct, closes && !isProduct
	}
	return opens && !isInWord(previous), closes && !isInWord(next)
}

// isInWord tells whether a character belongs to a word that has spaces around.
func isInWord(char rune) bool {
	hasSpaces := !isCJK(char) && !unicode.Is(unicode.Thai, char)
	return hasSpaces && unicode.In(char, unicode.L, unicode.M, unicode.N)
}

// hasContent tells whether a text is not only punctuation, as in "^_^".
func hasContent(text []rune) bool {
	return slices.ContainsFunc(text, func(char rune) bool {
		return unicode.In(char, unicode.L, unicode.N, unicode.So)
	})
}

// only returns the characters of a text for which keep is true.
func (t StyledText) only(keep func(rune) bool) StyledText {
	var kept StyledText
	for i, char := range t.chars {
		if keep(char) {
			kept.add(t.styles[i], char)
		}
	}
	return kept
}

// withQuotationMarks puts them around each quote. In text from right to left,
// the one that opens is the one that closes in the others.
func (t StyledText) withQuotationMarks(rtl bool) StyledText {
	opening, closing := '“', '”'
	if rtl {
		opening, closing = closing, opening
	}
	isQuoted := func(i int) bool { return i >= 0 && i < len(t.chars) && t.styles[i]&Quote != 0 }
	var text StyledText
	last := -1 // character of the quote, without the spaces after it
	for i, char := range t.chars {
		if isQuoted(i) && !unicode.IsSpace(char) {
			if last < 0 {
				text.add(t.styles[i], opening)
			}
			last = i
		}
		text.add(t.styles[i], char)
		if last >= 0 && !isQuoted(i+1) {
			end := len(text.chars) - (i - last)
			text.chars = slices.Insert(text.chars, end, closing)
			text.styles = slices.Insert(text.styles, end, t.styles[last])
			last = -1
		}
	}
	return text
}
