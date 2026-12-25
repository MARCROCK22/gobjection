package main

import (
	"strings"

	"golang.org/x/image/font"
)

const (
	fontSize     = 30
	maxLineWidth = 440 // pixels
	linesPerPage = 3

	typingSpeedMs = 50    // per byte of text
	pageIdleMs    = 2_000 // how long a finished page stays on screen
)

// Page is the text that fits in the textbox at once, typed little by little.
type Page struct {
	text   string // lines separated by "\n"
	typed  []typedChar
	doneMs float64 // when the last character shows up
}

// typedChar says that Page.text[:end] is visible from showAtMs onwards.
type typedChar struct {
	end      int
	showAtMs float64
}

// paginate splits content into pages. Each page starts being typed pageIdleMs
// after the last character of the previous one.
func paginate(face font.Face, content string) []Page {
	var pages []Page
	startMs := 0.0
	lines := wrapText(face, content, maxLineWidth)
	for len(lines) > 0 {
		n := min(linesPerPage, len(lines))
		page := newPage(lines[:n], startMs)
		pages = append(pages, page)
		startMs = page.doneMs + pageIdleMs
		lines = lines[n:]
	}
	return pages
}

func newPage(lines []string, startMs float64) Page {
	var text strings.Builder
	page := Page{doneMs: startMs}
	bytesBefore := 0 // bytes of the previous lines, without the line breaks
	for i, line := range lines {
		if i > 0 {
			text.WriteByte('\n')
		}
		for offset, char := range line {
			if char == '\n' || char == '\t' {
				continue
			}
			text.WriteRune(char)
			page.doneMs = startMs + float64(bytesBefore+offset+1)*typingSpeedMs
			page.typed = append(page.typed, typedChar{end: text.Len(), showAtMs: page.doneMs})
		}
		bytesBefore += len(line)
	}
	page.text = text.String()
	return page
}

// textAt returns the text visible at elapsedMs and whether it is complete.
func (p Page) textAt(elapsedMs float64) (text string, complete bool) {
	end := 0
	for _, char := range p.typed {
		if char.showAtMs > elapsedMs {
			return p.text[:end], false
		}
		end = char.end
	}
	return p.text, true
}

// wrapText breaks content into lines of at most maxWidth pixels.
func wrapText(face font.Face, content string, maxWidth int) []string {
	var lines []string
	line := ""
	for _, char := range content {
		longer := line + string(char)
		if font.MeasureString(face, strings.TrimLeft(longer, " ")).Floor() > maxWidth {
			lines = append(lines, strings.TrimLeft(line, " "))
			longer = string(char)
		}
		line = longer
	}
	if line != "" {
		lines = append(lines, strings.TrimLeft(line, " "))
	}
	return lines
}
