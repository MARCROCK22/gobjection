package video

import (
	"fmt"
	"gobjection/constants"
	"os"
	"path/filepath"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

func (v *Video) FontFace(fontSize float64) font.Face {
	igiariCyrillicFontPath := filepath.Join(constants.CWD(), "assets", "textbox", "font", "igiari-cyrillic", "igiari-cyrillic.ttf")
	fontBytes, err := os.ReadFile(igiariCyrillicFontPath)
	if err != nil {
		panic(fmt.Errorf("failed to read font file: %v", err))
	}

	f, err := opentype.Parse(fontBytes)
	if err != nil {
		panic(fmt.Errorf("failed to parse font: %v", err))
	}

	face, err := opentype.NewFace(f, &opentype.FaceOptions{
		Size:    fontSize,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		panic(fmt.Errorf("failed to create font face: %v", err))
	}
	return face
}
