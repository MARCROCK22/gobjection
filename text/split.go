package text

import (
	"fmt"
	"gobjection/global"
	"image/color"
	"math"

	"golang.org/x/image/font"
)

func SplitText(face font.Face, message []global.ParsedChar, maxWidth float64) [][]global.ParsedChar {
	var lines [][]global.ParsedChar = make([][]global.ParsedChar, 0)
	var currentLine []global.ParsedChar = make([]global.ParsedChar, 0)

	for _, r := range message {
		if r.Char == '\n' {
			continue
		}
		var testLine string
		for _, char := range currentLine {
			testLine += string(char.Char)
		}
		testLine += string(r.Char)
		advance := font.MeasureString(face, testLine)
		pixels := float64(advance) / 64.0

		if pixels <= maxWidth {
			currentLine = append(currentLine, r)
		} else {
			if len(currentLine) > 0 {
				lines = append(lines, currentLine)
			}
			currentLine = make([]global.ParsedChar, 0)
			currentLine = append(currentLine, r)
		}
	}

	if len(currentLine) > 0 {
		lines = append(lines, currentLine)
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

func RgbaStringToColorRGBA(hexRGBA string) color.RGBA {
	if len(hexRGBA) != 9 {
		panic(fmt.Sprintf("Invalid RGBA hex string: %s", hexRGBA))
	}

	var r, g, b, a uint8
	fmt.Sscanf(hexRGBA, "#%02x%02x%02x%02x", &r, &g, &b, &a)

	return color.RGBA{R: r, G: g, B: b, A: a}
}
