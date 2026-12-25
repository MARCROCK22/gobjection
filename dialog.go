package main

import (
	"slices"
	"strings"

	"golang.org/x/image/font"
)

const (
	fontSize     = 30
	maxLineWidth = 440 // pixels
	linesPerPage = 3

	typingSpeedMs = 50    // per character
	pageIdleMs    = 2_000 // how long a finished page stays on screen
)

// paginate splits content into pages: the texts that fit in the textbox at
// once, with their lines separated by "\n".
func paginate(face font.Face, content string) []string {
	var pages []string
	for lines := range slices.Chunk(wrapText(face, content, maxLineWidth), linesPerPage) {
		pages = append(pages, strings.Join(lines, "\n"))
	}
	return pages
}

// wrapText breaks content between words into lines of at most maxWidth pixels.
// Only the words that are wider than a whole line are split.
func wrapText(face font.Face, content string, maxWidth int) []string {
	fits := func(line string) bool {
		return font.MeasureString(face, line).Floor() <= maxWidth
	}

	var lines []string
	line := ""
	for _, word := range strings.Fields(content) {
		if line != "" && fits(line+" "+word) {
			line += " " + word
			continue
		}
		if line != "" {
			lines = append(lines, line)
			line = ""
		}
		for _, char := range word {
			if line != "" && !fits(line+string(char)) {
				lines = append(lines, line)
				line = ""
			}
			line += string(char)
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}
