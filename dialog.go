package main

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxLineWidth = 440 // pixels
	linesPerPage = 3

	typingSpeedMs = 50    // per character
	pageIdleMs    = 2_000 // how long a finished page stays on screen
)

var (
	// blankLines separate paragraphs.
	blankLines = regexp.MustCompile(`\n\s*\n`)

	// sentenceEnd captures the punctuation at the end of a sentence that has
	// another one after it. It includes the one of Arabic, Hindi, Burmese,
	// Amharic and Khmer. Japanese has no space in between, and a quote
	// followed by "と" is not over yet.
	sentenceEnd = regexp.MustCompile(`([.!?…؟۔।။።។]["'”“’»)]*)[ \n][^\p{Ll}]|([。！？]+[」』）]*)[^。！？」』）と]`)

	// abbreviation matches texts whose final period does not end a sentence,
	// such as "Mr." or "J.".
	abbreviation = regexp.MustCompile(`(?i)(^|[^\p{L}])(sra?|srta|dra?|mrs?|ms|prof|lic|uds?|\p{L})\.$`)
)

// Characters that a line of Japanese cannot start or end with.
const (
	notFirstInLine = "、。，．・：；！？」』）】〉》〕ー〜々ぁぃぅぇぉっゃゅょゎァィゥェォッャュョヮ,.:;!?)]”’»…"
	notLastInLine  = "「『（【〈《〔([“‘«¿¡"
)

// Page is a text that fits in the textbox at once.
type Page struct {
	Text   string // lines separated by "\n"
	RTL    bool   // whether it is read from right to left
	Styles Styles // of the characters of Text
}

// paginate splits content into pages. Line breaks in content are kept, and
// every paragraph starts on a new page.
func paginate(font *Font, content string) []Page {
	var pages []Page
	for _, paragraph := range blankLines.Split(joinAccents(content), -1) {
		styled := parseStyles(paragraph).only(font.canDraw)
		rtl := isRTL(string(styled.chars))
		styled = styled.withQuotationMarks(rtl)

		text, rest := "", markThaiWords(trimSpaces(string(styled.chars)))
		letters := styled.only(isVisible).styles // what follows only changes the spaces
		for rest != "" {
			text, rest = cutPage(font, rest, letters, rtl)
			page := Page{Text: withoutWordBreaks(text), RTL: rtl}
			page.Styles, letters = takeStyles(page.Text, letters)
			pages = append(pages, page)
		}
	}
	return pages
}

// typingSteps returns how many characters are visible after typing each letter,
// starting with none. Marks are typed along with the letter that they go on.
func (p Page) typingSteps() []int {
	steps := []int{0}
	for i, char := range []rune(p.Text) {
		if i > 0 && unicode.IsMark(char) {
			steps[len(steps)-1] = i + 1
		} else {
			steps = append(steps, i+1)
		}
	}
	return steps
}

// trimSpaces removes empty lines and leaves a single space between words.
func trimSpaces(text string) string {
	var lines []string
	for line := range strings.Lines(text) {
		if words := strings.Fields(line); len(words) > 0 {
			lines = append(lines, strings.Join(words, " "))
		}
	}
	return strings.Join(lines, "\n")
}

// cutPage splits text after the lines that fit in a page. To read better, the
// page is cut shorter if it would end with the start of a sentence or leave a
// single line for the next page. letters are the styles of its visible
// characters, and there may be more.
func cutPage(font *Font, text string, letters []Style, rtl bool) (page, rest string) {
	var lines []string
	var ends []int // where each line ends in text
	rest = text
	lettersLeft := letters
	for rest != "" && len(lines) < linesPerPage {
		start := len(text) - len(rest)
		var line string
		line, rest = cutLine(font, rest, lettersLeft, rtl)
		_, lettersLeft = takeStyles(line, lettersLeft)
		lines = append(lines, line)
		ends = append(ends, start+len(line))
	}
	if rest == "" {
		return strings.Join(lines, "\n"), ""
	}

	last := len(ends) - 1
	end := lastSentenceEnd(text, ends[last-1], ends[last])
	if _, afterNextLine := cutLine(font, rest, lettersLeft, rtl); end == 0 && afterNextLine == "" {
		end = lastSentenceEnd(text, ends[last-2], ends[last-1])
		if end == 0 {
			end = ends[last-1]
		}
	}
	if end == 0 {
		return strings.Join(lines, "\n"), rest
	}
	page, _ = cutPage(font, text[:end], letters, rtl)
	return page, strings.TrimLeft(text[end:], " \n"+string(wordBreak))
}

// lastSentenceEnd returns the last position between from and to where a
// sentence of text ends, or 0 if there is none.
func lastSentenceEnd(text string, from, to int) int {
	last := 0
	for _, match := range sentenceEnd.FindAllStringSubmatchIndex(text, -1) {
		end := max(match[3], match[5]) // only one of the groups matches
		if from <= end && end <= to && !abbreviation.MatchString(text[:end]) {
			last = end
		}
	}
	return last
}

// cutLine splits text after its first line: up to a line break or the last word
// that fits. A word is only split if it is wider than a whole line.
func cutLine(font *Font, text string, letters []Style, rtl bool) (line, rest string) {
	line, rest, _ = strings.Cut(text, "\n")
	end, next := 0, 0 // last place where the line can be cut
	var previous rune
	for i, char := range line + " " {
		isSpace := char == ' ' || char == wordBreak
		if isSpace || canCutBetween(previous, char) {
			if !fitsInLine(font, line[:i], letters, rtl) {
				if end == 0 {
					end = cutWord(font, line[:i], letters, rtl)
					next = end
				}
				return text[:end], text[next:]
			}
			end, next = i, i
			if isSpace {
				next += utf8.RuneLen(char)
			}
		}
		previous = char
	}
	return line, rest
}

// cutWord returns where to split a word that is wider than a line, without
// separating marks and Thai vowels from their letter.
func cutWord(font *Font, word string, letters []Style, rtl bool) int {
	end := len(word)
	var previous rune
	for i, char := range word {
		if i > 0 && canCutThai(previous, char) {
			if end < len(word) && !fitsInLine(font, word[:i], letters, rtl) {
				break
			}
			end = i
		}
		previous = char
	}
	return end
}

func fitsInLine(font *Font, text string, letters []Style, rtl bool) bool {
	line := withoutWordBreaks(text)
	styles, _ := takeStyles(line, letters)
	_, width := font.layoutStyled(line, styles, rtl)
	return width.Floor() <= maxLineWidth
}

func withoutWordBreaks(text string) string {
	return strings.ReplaceAll(text, string(wordBreak), "")
}

// canCutBetween tells whether a line can be cut between two characters that
// have no space in between, which only happens in Japanese.
func canCutBetween(left, right rune) bool {
	return (isCJK(left) || isCJK(right)) && left != ' ' &&
		!strings.ContainsRune(notLastInLine, left) &&
		!strings.ContainsRune(notFirstInLine, right)
}
