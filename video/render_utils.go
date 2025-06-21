package video

import (
	"fmt"
	"gobjection/act"
	"gobjection/characters"
	"gobjection/constants"
	"gobjection/global"
	"image"
	"image/gif"
	"os"
	"path/filepath"
)

func LoadImage(imagePath string) (image.Image, error) {
	imageFile, err := os.Open(imagePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open image: %v", err)
	}
	defer imageFile.Close()

	img, _, err := image.Decode(imageFile)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %v", err)
	}
	return img, nil
}

func LoadGif(gifPath string) (*gif.GIF, error) {
	gifFile, err := os.Open(gifPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open gif: %v", err)
	}
	defer gifFile.Close()
	gifImg, err := gif.DecodeAll(gifFile)
	if err != nil {
		return nil, fmt.Errorf("failed to decode gif: %v", err)
	}
	return gifImg, nil
}

func LoadBg(side string) image.Image {
	bg, err := LoadImage(filepath.Join(constants.CWD(), "assets", "bg", fmt.Sprintf("bg_%s.png", side)))
	if err != nil {
		panic(fmt.Sprintf("failed to load background image: %v", err))
	}
	return bg
}

func LoadAjBench(side string) image.Image {
	ajBench, err := LoadImage(filepath.Join(constants.CWD(), "assets", "fg", fmt.Sprintf("aj_bench_%s.png", side)))
	if err != nil {
		panic(fmt.Sprintf("failed to load bench image: %v", err))
	}
	return ajBench
}

func LoadMainBox() image.Image {
	mainBox, err := LoadImage(filepath.Join(constants.CWD(), "assets", "textbox", "mainbox.png"))
	if err != nil {
		panic(fmt.Sprintf("failed to load main box image: %v", err))
	}
	return mainBox
}

func GetCharacterSide(id characters.Character) string {
	switch id {
	case characters.Edgeworth,
		characters.Klavier:
		return "right"
	case characters.Phoenix:
		return "left"
	default:
		panic(fmt.Sprintf("unknown character side for %s", id))
	}
}

func ParseDialogContent(dialog *act.Dialog) []global.ParsedChar {
	var timeElapsed float64
	var lastShowAt float64
	parsed := []global.ParsedChar{}

	for _, content := range dialog.Content {
		for i, char := range content.Line {
			showAt := float64(i+1)*float64(content.Speed.Milliseconds()) + float64(content.Delay.Milliseconds()) + timeElapsed
			parsed = append(parsed, global.ParsedChar{
				Char:        char,
				ShowAt:      showAt,
				Color:       content.Color,
				IsIdleFrame: i == 0,
			})
			lastShowAt = showAt
		}
		timeElapsed = lastShowAt
	}

	return parsed
}

func GetLastNPageOfChunk[T any](chunk []T, chunkSize int) []T {
	l := len(chunk)
	if l == 0 {
		return nil
	}
	module := l % chunkSize
	if module == 0 {
		return chunk[l-chunkSize:]
	}
	return chunk[l-module:]
}

func GetParsedCharsFromElapsedTime(parsed []global.ParsedChar, timeElapsed float64) []global.ParsedChar {
	var chars []global.ParsedChar
	for _, char := range parsed {
		if char.ShowAt <= timeElapsed {
			chars = append(chars, char)
		}
	}
	return chars
}
