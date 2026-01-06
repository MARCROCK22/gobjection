package main

import (
	"fmt"
	"image"
	"image/draw"
	"image/gif"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/disintegration/imaging"
	"github.com/fogleman/gg"
	"golang.org/x/image/font"
)

func GetGifPathAndSoundFromName(name string) (string, string) {
	switch name {
	case "phoenix-deskslam":
		return "assets/characters/phoenix/phoenix-deskslam.gif", "assets/sound/sfx-deskslam.wav"
	case "klavier-guitar":
		return "assets/characters/klavier/klavier-guitars.gif", "assets/sound/sfx-guitar.mp3"
	}
	log.Panicf("unknown gif name: %s", name)
	return "", ""
}

func GetGenderFromCharacterName(name string) string {
	switch name {
	case "phoenix", "klavier":
		return "male"
	case "maya", "franziska":
		return "female"
	}
	log.Panicf("unknown character name: %s", name)
	return ""
}

var cacheFontBytes = make(map[string][]byte)

func LoadFontBytes(path string) []byte {
	if data, ok := cacheFontBytes[path]; ok {
		return data
	}
	fontBytes, err := os.ReadFile(path)
	if err != nil {
		log.Panicf("failed to read font file from path %s: %v", path, err)
	}
	cacheFontBytes[path] = fontBytes
	return fontBytes
}

var cachedFontFaces = make(map[string]map[float64]font.Face)

func LoadFontFace(path string, size float64) font.Face {
	if face, ok := cachedFontFaces[path][size]; ok {
		return face
	}

	fontFace, err := gg.LoadFontFace(path, size)
	if err != nil {
		log.Panicf("failed to load font face from path %s: %v", path, err)
	}

	if cachedFontFaces[path] == nil {
		cachedFontFaces[path] = make(map[float64]font.Face)
	}
	cachedFontFaces[path][size] = fontFace
	return fontFace
}

var cachedImages = make(map[string]map[float64]image.Image)

func LoadImage(path string, scale float64) image.Image {
	if img, ok := cachedImages[path][scale]; ok {
		return img
	}

	img, err := gg.LoadImage(path)
	if err != nil {
		log.Panicf("failed to load image from path %s: %v", path, err)
	}
	if cachedImages[path] == nil {
		cachedImages[path] = make(map[float64]image.Image)
	}

	scale = max(0, scale)
	if scale != 1 {
		w := int(float64(img.Bounds().Dx()) * scale)
		h := int(float64(img.Bounds().Dy()) * scale)
		resizedImg := imaging.Resize(img, w, h, imaging.NearestNeighbor)
		img = resizedImg
	}

	cachedImages[path][scale] = img
	return img
}

var cachedGifs = make(map[string]map[float64]*gif.GIF)

func LoadGif(path string, scale float64) *gif.GIF {
	if g, ok := cachedGifs[path][scale]; ok {
		return g
	}
	file, err := os.Open(path)
	if err != nil {
		log.Panicf("failed to open gif from path %s: %v", path, err)
	}
	defer file.Close()

	if cachedGifs[path] == nil {
		cachedGifs[path] = make(map[float64]*gif.GIF)
	}

	if scale == 1 {
		g, err := gif.DecodeAll(file)
		if err != nil {
			log.Panicf("failed to decode gif from path %s: %v", path, err)
		}
		if cachedGifs[path] == nil {
			cachedGifs[path] = make(map[float64]*gif.GIF)
		}
		cachedGifs[path][scale] = g
		return g
	}

	oldGif, err := gif.DecodeAll(file)
	if err != nil {
		log.Panicf("failed to decode gif from path %s: %v", path, err)
	}

	newGif := &gif.GIF{
		Delay:           oldGif.Delay,
		LoopCount:       oldGif.LoopCount,
		Disposal:        oldGif.Disposal,
		Config:          oldGif.Config,
		BackgroundIndex: oldGif.BackgroundIndex,
	}
	for _, frame := range oldGif.Image {
		w := int(float64(frame.Bounds().Dx()) * scale)
		h := int(float64(frame.Bounds().Dy()) * scale)

		resizedImage := imaging.Resize(frame, w, h, imaging.NearestNeighbor)
		newFrame := image.NewPaletted(resizedImage.Bounds(), frame.Palette)
		draw.Draw(newFrame, newFrame.Bounds(), resizedImage, image.Point{}, draw.Over)
		newGif.Image = append(newGif.Image, newFrame)
	}

	cachedGifs[path][scale] = newGif
	return newGif
}

// this function was made with love by gemini
func (v *Video) Save(outputPath string) {
	framesDir := "frames"
	framePattern := filepath.ToSlash(filepath.Join(framesDir, "frame-%d.png"))

	filterScriptFile := "ffmpeg_filter_script.txt"
	framerate := strconv.FormatFloat(v.fps, 'f', -1, 64)

	args := []string{
		"-y",
		"-framerate", framerate,
		"-i", framePattern,
	}

	var filterBuilder strings.Builder
	var audioTags []string

	for i, audio := range v.audios {
		cleanPath := filepath.ToSlash(audio.Path)

		if audio.Duration > 0 {
			args = append(args, "-stream_loop", "-1")
		}

		args = append(args, "-i", cleanPath)

		inputIndex := i + 1

		currentNode := fmt.Sprintf("%d:a", inputIndex)

		if audio.Duration > 0 {
			trimmedTag := fmt.Sprintf("trim%d", i)
			durationSec := audio.Duration.Seconds()

			filterBuilder.WriteString(fmt.Sprintf("[%s]atrim=duration=%f[%s];\n", currentNode, durationSec, trimmedTag))

			currentNode = trimmedTag
		}

		outTag := fmt.Sprintf("a%d", i)
		audioTags = append(audioTags, outTag)

		line := fmt.Sprintf("[%s]adelay=%d|%d[%s];\n", currentNode, audio.OffsetMs, audio.OffsetMs, outTag)
		filterBuilder.WriteString(line)
	}

	for _, tag := range audioTags {
		fmt.Fprintf(&filterBuilder, "[%s]", tag)
	}
	fmt.Fprintf(&filterBuilder, "amix=inputs=%d:dropout_transition=0:normalize=0[outa]", len(v.audios))

	if err := os.WriteFile(filterScriptFile, []byte(filterBuilder.String()), 0644); err != nil {
		panic(err)
	}

	args = append(args,
		"-filter_complex_script", filterScriptFile,
		"-map", "0:v",
		"-map", "[outa]",
		"-c:v", "libx264",
		"-pix_fmt", "yuv420p",
		"-c:a", "aac",
		outputPath,
	)

	cmd := exec.Command("ffmpeg", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Printf("Error: Asegúrate de tener FFmpeg instalado y en el PATH.\n%v\n", err)
		return
	}

	fmt.Println("¡Éxito! Video renderizado.")
}
