package video

import (
	"fmt"
	"image"
	"image/gif"
	"os"
	"path/filepath"
)

func CWD() string {
	cwd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	return cwd
}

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
	bg, err := LoadImage(filepath.Join(CWD(), "assets", "bg", fmt.Sprintf("bg_%s.png", side)))
	if err != nil {
		panic(fmt.Sprintf("failed to load background image: %v", err))
	}
	return bg
}

func LoadAjBench(side string) image.Image {
	ajBench, err := LoadImage(filepath.Join(CWD(), "assets", "fg", fmt.Sprintf("aj_bench_%s.png", side)))
	if err != nil {
		panic(fmt.Sprintf("failed to load bench image: %v", err))
	}
	return ajBench
}

func LoadMainBox() image.Image {
	mainBox, err := LoadImage(filepath.Join(CWD(), "assets", "textbox", "mainbox.png"))
	if err != nil {
		panic(fmt.Sprintf("failed to load main box image: %v", err))
	}
	return mainBox
}
