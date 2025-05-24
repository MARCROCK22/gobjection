package text

import (
	"math"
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

func Chunk[T any](array []T, size int) [][]T {
	if size <= 0 {
		return nil
	}

	length := len(array)
	numChunks := int(math.Ceil(float64(length) / float64(size)))
	result := make([][]T, numChunks)

	index := 0
	resIndex := 0
	for index < length {
		end := min(index+size, length)
		result[resIndex] = array[index:end]
		index += size
		resIndex++
	}

	return result
}
