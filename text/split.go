package text

import (
	"strings"

	"golang.org/x/image/font"
)

func SplitText(face font.Face, message string, maxWidth float64) []string {
	message = strings.ReplaceAll(message, "\n", " ")
	var lines []string
	var currentLine strings.Builder

	for _, r := range message {
		testLine := currentLine.String() + string(r)
		advance := font.MeasureString(face, testLine)
		pixels := float64(advance) / 64.0

		if pixels <= maxWidth {
			currentLine.WriteString(string(r))
		} else {
			if currentLine.Len() > 0 {
				lines = append(lines, currentLine.String())
			}
			currentLine.Reset()
			currentLine.WriteString(string(r))
		}
	}

	if currentLine.Len() > 0 {
		lines = append(lines, currentLine.String())
	}

	return lines
}
