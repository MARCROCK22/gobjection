package main

import (
	"image"
	"image/color"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// describe returns a text with its styles between braces, such as "{b|bold}".
func describe(chars []rune, styleOf func(int) Style) string {
	const letters = "biwskq" // in the order of the constants
	var text strings.Builder
	var last Style
	for i, char := range chars {
		if style := styleOf(i); style != last {
			if last != 0 {
				text.WriteByte('}')
			}
			if style != 0 {
				text.WriteByte('{')
				for j, letter := range letters {
					if style&(1<<j) != 0 {
						text.WriteRune(letter)
					}
				}
				text.WriteByte('|')
			}
			last = style
		}
		text.WriteRune(char)
	}
	if last != 0 {
		text.WriteByte('}')
	}
	return text.String()
}

func TestParseStyles(t *testing.T) {
	tests := []struct{ name, content, want string }{
		{"none", "It is normal.", "It is normal."},
		{"italic", "It is *normal*.", "It is {i|normal}."},
		{"bold", "**Never** again", "{b|Never} again"},
		{"both", "***Never*** again", "{bi|Never} again"},
		{"wave", "~We won!~", "{w|We won!}"},
		{"shake", "I ^did nothing^!", "I {s|did nothing}!"},
		{"key", "It was ==the butler==.", "It was {k|the butler}."},
		{"one inside of another", "**It was *the* butler**", "{b|It was }{bi|the}{b| butler}"},
		{"ending at once", "**It was *him***", "{b|It was }{bi|him}"},
		{"starting at once", "***It* was him**", "{bi|It}{b| was him}"},
		{"crossed", "*It ~was* him~", "{i|It }{iw|was}{w| him}"},
		{"in two lines", "~We\nwon!~", "{w|We\nwon!}"},
		{"part of a word", "**un**fair", "{b|un}fair"},
		{"without spaces around", "これは~本当~です", "これは{w|本当}です"},
		{"with emojis inside", "**wow 🎉**", "{b|wow 🎉}"},

		{"quote", "He said:\n> I did it.\nReally!", "He said:\n{q| I did it.}\nReally!"},
		{"quote of two lines", "> I did it.\n> Me.", "{q| I did it.\n Me.}"},
		{"styles in a quote", "> I *did* it.", "{q| I }{iq|did}{q| it.}"},
		{"not a quote", ">:( no\n1 > 0", ">:( no\n1 > 0"},

		{"without a pair", "5* hotel, ~10 people, 2^3, a == b", "5* hotel, ~10 people, 2^3, a == b"},
		{"with spaces inside", "2 * 3 * 4, ~ 5 ~", "2 * 3 * 4, ~ 5 ~"},
		{"products and ranges", "2*3*4, 10~20 or 30~40", "2*3*4, 10~20 or 30~40"},
		{"a product and a note", "2*3 is 6*", "2*3 is 6*"},
		{"an approximate range", "~5~10 people", "~5~10 people"},
		{"one more than a pair", "*a* b*", "{i|a} b*"},
		{"in Korean messages", "네~알겠습니다~", "네~알겠습니다~"},
		{"faces", "^_^ *-* ~_~ ^^", "^_^ *-* ~_~ ^^"},
		{"other lengths", "~~no~~ ****no**** ===no===", "~~no~~ ****no**** ===no==="},
		{"the last one that opens", "*a *b*", "*a {i|b}"},
		{"escaped", `\*a* \~b~ \==c== \> d`, "*a* ~b~ ==c== > d"},
		{"other backslashes", `C:\Users ¯\_(ツ)_/¯`, `C:\Users ¯\_(ツ)_/¯`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			text := parseStyles(test.content)
			if got := describe(text.chars, func(i int) Style { return text.styles[i] }); got != test.want {
				t.Errorf("got  %q\nwant %q", got, test.want)
			}
		})
	}
}

func describePage(page Page) string {
	return describe([]rune(page.Text), page.Styles.of)
}

func TestStylesOfPages(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    []string
	}{
		{"none", "Hello", []string{"Hello"}},
		{"quote", "He said:\n>  I did it. \nReally!", []string{"He said:\n{q|“I} {q|did} {q|it.”}\nReally!"}},
		{"quote of two lines", "> I did it.\n>\n> Me.", []string{"{q|“I} {q|did} {q|it.}\n{q|Me.”}"}},
		{"two quotes", "> Yes.\nAnd then:\n> No.", []string{"{q|“Yes.”}\nAnd then:\n{q|“No.”}"}},
		{"quote in Hebrew", "> שלום", []string{"{q|”שלום“}"}},
		{"empty quote", ">\nHello", []string{"Hello"}},
		{"quote with only an emoji", "> 🎉\nHello", []string{"Hello"}},
		{"what can't be drawn", "🎉 **wow 🎉** e\u0301 *e\u0301*", []string{"{b|wow} é {i|é}"}},
		{"paragraphs are apart", "*a\n\nb*", []string{"*a", "b*"}},
		{
			"several pages",
			"The witness says that she saw the *defendant* leave through the back door of ==the building before== midnight.",
			[]string{
				"The witness says that she saw\nthe {i|defendant} leave through the",
				"back door of {k|the} {k|building} {k|before}\nmidnight.",
			},
		},
		{
			"bold is wider",
			"**The witness says that she saw the defendant**",
			[]string{"{b|The} {b|witness} {b|says} {b|that} {b|she}\n{b|saw} {b|the} {b|defendant}"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var got []string
			for _, page := range paginate(textFont(), test.content) {
				got = append(got, describePage(page))
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("got  %q\nwant %q", got, test.want)
			}
		})
	}
}

// TestStylesFollowTheirLetters checks random texts: cutting them in lines and
// pages must neither change the style of a letter nor make a line too wide.
func TestStylesFollowTheirLetters(t *testing.T) {
	pieces := []string{
		"*", "**", "***", "~", "^", "==", "\\", " ", " ", " ", "\n", "\n> ", "\n\n", "\u200b", "🎉", "e\u0301", "...", "! ", "? “", "10",
		"testimony", "a", "WWWWWWWWWWWWWWWWWWWWWWWW", "Привет", "ένσταση", "異議があります", "이의", "اعتراض", "התנגדות", "ผมขอคัดค้านครับ",
	}
	font := textFont()
	random := rand.New(rand.NewPCG(1, 2))
	for range 1_000 {
		var content strings.Builder
		for range 1 + random.IntN(30) {
			content.WriteString(pieces[random.IntN(len(pieces))])
		}

		var want, got StyledText
		for _, paragraph := range blankLines.Split(joinAccents(content.String()), -1) {
			text := parseStyles(paragraph).only(font.canDraw)
			text = text.withQuotationMarks(isRTL(string(text.chars))).only(isVisible)
			want.chars = append(want.chars, text.chars...)
			want.styles = append(want.styles, text.styles...)
		}
		for _, page := range paginate(font, content.String()) {
			start := 0
			for line := range strings.SplitSeq(page.Text, "\n") {
				chars := []rune(line)
				var styles Styles
				if page.Styles != "" {
					styles = page.Styles[start : start+len(chars)]
				}
				start += len(chars) + 1
				if _, width := font.layoutStyled(line, styles, page.RTL); width.Floor() > maxLineWidth {
					t.Errorf("the line %q of %q is %v wide", line, content.String(), width)
				}
				for i, char := range chars {
					if isVisible(char) {
						got.add(styles.of(i), char)
					}
				}
			}
		}
		if !slices.Equal(got.chars, want.chars) || !slices.Equal(got.styles, want.styles) {
			t.Errorf("%q\ngot  %q\nwant %q", content.String(),
				describe(got.chars, func(i int) Style { return got.styles[i] }),
				describe(want.chars, func(i int) Style { return want.styles[i] }))
		}
	}
}

// textPixels returns the pixels of the first page of a text that are not black.
func textPixels(content string, elapsedMs float64) map[image.Point]color.RGBA {
	painter := NewPainter()
	page := paginate(textFont(), content)[0]
	painter.drawText(page, len([]rune(page.Text)), elapsedMs)
	pixels := make(map[image.Point]color.RGBA)
	for y := range videoHeight {
		for x := range videoWidth {
			if pixel := painter.canvas.RGBAAt(x, y); pixel.A > 0 {
				pixels[image.Pt(x, y)] = pixel
			}
		}
	}
	return pixels
}

func TestStylesAreDrawn(t *testing.T) {
	const text = "Objection"
	plain := textPixels(text, 0)
	same := func(a, b map[image.Point]color.RGBA) bool {
		for point, pixel := range a {
			if b[point] != pixel {
				return false
			}
		}
		return len(a) == len(b)
	}

	if bold := textPixels("**"+text+"**", 0); len(bold) < len(plain)*5/4 {
		t.Errorf("bold has %d pixels, and without it there are %d", len(bold), len(plain))
	}
	if italic := textPixels("*"+text+"*", 0); same(italic, plain) || len(italic) < len(plain)*9/10 {
		t.Errorf("italic has %d pixels, and without it there are %d", len(italic), len(plain))
	}
	for content, want := range map[string]image.Image{"==" + text + "==": key, "> " + text: quote} {
		solid := color.RGBAModel.Convert(want.At(0, 0))
		found := false
		for _, pixel := range textPixels(content, 0) {
			found = found || pixel == solid
			if pixel.R == pixel.G && pixel.G == pixel.B {
				t.Fatalf("a pixel of %q is %v", content, pixel)
			}
		}
		if !found {
			t.Errorf("%q is not %v", content, solid)
		}
	}
	for _, content := range []string{"~" + text + "~", "^" + text + "^"} {
		if same(textPixels(content, 0), textPixels(content, 300)) {
			t.Errorf("%q does not move", content)
		}
		if !same(textPixels(content, 300), textPixels(content, 300)) {
			t.Errorf("%q is not always drawn the same", content)
		}
	}
	if !same(plain, textPixels(text, 300)) {
		t.Error("a text without styles moves")
	}
}

func TestLettersOfAWaveAreAtDifferentHeights(t *testing.T) {
	topOf := func(text string) int {
		top := videoHeight
		for point := range textPixels(text, 0) {
			top = min(top, point.Y)
		}
		return top
	}
	// All the letters are equal, so only their place in the wave changes.
	if still, wave := topOf("oooooooooo"), topOf("~oooooooooo~"); wave != still-waveHeight {
		t.Errorf("the highest letter is at %d, want %d", wave, still-waveHeight)
	}
	if first, still := topOf("~o~"), topOf("o"); first != still {
		t.Errorf("the first letter starts at %d, want %d", first, still)
	}
}

func TestMovingTogether(t *testing.T) {
	for line, want := range map[string][]int{
		"ab c":    {0, 1, 2, 3},
		"ที่น":    {0, 0, 0, 3},
		"لا يا b": {0, 0, 2, 3, 3, 5, 6},
	} {
		if got := movingTogether([]rune(line)); !slices.Equal(got, want) {
			t.Errorf("%q: got %v, want %v", line, got, want)
		}
	}
}

func TestOnlyMovingTextNeedsNewFrames(t *testing.T) {
	different := func(content string) int {
		seen := make(map[Frame]bool)
		for _, frame := range newVideo(Data{Kind: "dialog", CharacterName: "polly", Content: content}).frames {
			seen[Frame{Page: frame.Page, Typed: frame.Typed, ElapsedMs: frame.ElapsedMs}] = true
		}
		return len(seen)
	}
	if plain, bold := different("Hello"), different("**Hello**"); plain != bold {
		t.Errorf("bold needs %d frames instead of %d", bold, plain)
	}
	if still, moving := different("Hello"), different("~Hello~"); moving <= still {
		t.Errorf("text that moves has %d different frames, and still text has %d", moving, still)
	}
}
