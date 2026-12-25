package main

import (
	"regexp"
	"strings"

	"golang.org/x/image/font"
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
	// another one after it. Japanese has no space in between, and a quote
	// followed by "と" is not over yet.
	sentenceEnd = regexp.MustCompile(`([.!?…]["'”’»)]*)[ \n][^\p{Ll}]|([。！？]+[」』）]*)[^。！？」』）と]`)

	// abbreviation matches texts whose final period does not end a sentence,
	// such as "el Sr." or "J.".
	abbreviation = regexp.MustCompile(`(?i)(^|[^\p{L}])(sra?|srta|dra?|mrs?|ms|prof|lic|uds?|\p{L})\.$`)
)

// Characters that a line of Japanese cannot start or end with.
const (
	notFirstInLine = "、。，．・：；！？」』）】〉》〕ー〜々ぁぃぅぇぉっゃゅょゎァィゥェォッャュョヮ,.:;!?)]”’»…"
	notLastInLine  = "「『（【〈《〔([“‘«¿¡"
)

// paginate splits content into pages: the texts that fit in the textbox at
// once, with their lines separated by "\n". Line breaks in content are kept,
// and every paragraph starts on a new page.
func paginate(face *Font, content string) []string {
	var pages []string
	for _, paragraph := range blankLines.Split(content, -1) {
		page, rest := "", trimSpaces(face.drawable(paragraph))
		for rest != "" {
			page, rest = cutPage(face, rest)
			pages = append(pages, page)
		}
	}
	return pages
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
// single line for the next page.
func cutPage(face font.Face, text string) (page, rest string) {
	var lines []string
	var ends []int // where each line ends in text
	rest = text
	for rest != "" && len(lines) < linesPerPage {
		start := len(text) - len(rest)
		var line string
		line, rest = cutLine(face, rest)
		lines = append(lines, line)
		ends = append(ends, start+len(line))
	}
	if rest == "" {
		return strings.Join(lines, "\n"), ""
	}

	last := len(ends) - 1
	end := lastSentenceEnd(text, ends[last-1], ends[last])
	if _, afterNextLine := cutLine(face, rest); end == 0 && afterNextLine == "" {
		end = lastSentenceEnd(text, ends[last-2], ends[last-1])
		if end == 0 {
			end = ends[last-1]
		}
	}
	if end == 0 {
		return strings.Join(lines, "\n"), rest
	}
	page, _ = cutPage(face, text[:end])
	return page, strings.TrimLeft(text[end:], " \n")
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
func cutLine(face font.Face, text string) (line, rest string) {
	end, next := 0, 0 // last place where the line can be cut
	var previous rune
	for i, char := range text {
		if char == '\n' {
			return text[:i], text[i+1:]
		}
		if char == ' ' {
			end, next = i, i+1
		} else if canCutBetween(previous, char) {
			end, next = i, i
		}
		if font.MeasureString(face, text[:i]+string(char)).Floor() > maxLineWidth {
			if end == 0 {
				end, next = i, i
			}
			return text[:end], text[next:]
		}
		previous = char
	}
	return text, ""
}

// canCutBetween tells whether a line can be cut between two characters that
// have no space in between, which only happens in Japanese.
func canCutBetween(left, right rune) bool {
	return (isCJK(left) || isCJK(right)) && left != ' ' &&
		!strings.ContainsRune(notLastInLine, left) &&
		!strings.ContainsRune(notFirstInLine, right)
}
