package main

import (
	"bytes"
	"fmt"
	"image"
	"image/gif"
	"image/png"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/fogleman/gg"
	"github.com/gofrs/uuid/v5"
)

type Video struct {
	id      string
	options VideoOptions
	frames  []image.Image
	idx     int
}

func NewVideo(videoOptions VideoOptions) *Video {
	id, err := uuid.NewV4()
	if err != nil {
		log.Panicf("failed to generate uuid: %v", err)
	}
	return &Video{
		id:      id.String(),
		options: videoOptions,
	}
}

func (v *Video) Draw() {
	for _, data := range v.options.Data {
		err := v.DrawScene(data)
		if err != nil {
			log.Panicf("failed to draw scene: %v", err)
		}
	}
}

func (v *Video) DrawScene(data Data) error {
	dc := gg.NewContext(512, 384)
	var backgrund image.Image
	var character *gif.GIF

	switch data.CharacterName {
	case "phoenix":
		backgrund = LoadImage("assets/bg/bg_left.png")
		character = LoadGif("assets/characters/phoenix/phoenix-coffee-idle.gif")
	case "maya":
		backgrund = LoadImage("assets/bg/bg_left.png")
		character = LoadGif("assets/characters/maya.gif")
	case "klavier":
		backgrund = LoadImage("assets/bg/bg_right.png")
		character = LoadGif("assets/characters/klavier/klavier-guitars.gif")
	default:
		return fmt.Errorf("unknown character name: %s", data.CharacterName)
	}
	fmt.Printf("len(character.Image): %v\n", len(character.Image))

	fps := 18.0
	timePerFrameMs := 1000 / fps

	var currentDurationMs float64
	for {
		frameImg, ok := v.GetFrameFromElapsedTime(character, currentDurationMs, false)
		if !ok {
			break
		}

		dc.Push()
		dc.Scale(2, 2)
		dc.DrawImage(backgrund, 0, 0)
		dc.Pop()

		dc.Push()
		dc.Scale(2, 2)
		dc.DrawImage(frameImg, 0, 0)
		dc.Pop()

		pngEncoder := &png.Encoder{
			CompressionLevel: png.NoCompression,
		}

		var b = new(bytes.Buffer)
		if err := pngEncoder.Encode(b, dc.Image()); err != nil {
			log.Panicf("failed to encode frame %d to PNG: %v", v.idx, err)
		}
		if err := os.WriteFile(fmt.Sprintf("frames/frame-%d.png", v.idx), b.Bytes(), 0644); err != nil {
			log.Panicf("failed to save frame %d: %v", v.idx, err)
		}
		v.idx++
		currentDurationMs += timePerFrameMs
	}

	return nil
}

var cachedImages = make(map[string]image.Image)

func LoadImage(path string) image.Image {
	if img, ok := cachedImages[path]; ok {
		return img
	}

	img, err := gg.LoadImage(path)
	if err != nil {
		log.Panicf("failed to load image from path %s: %v", path, err)
	}
	cachedImages[path] = img
	return img
}

var cachedGifs = make(map[string]*gif.GIF)

func LoadGif(path string) *gif.GIF {
	if g, ok := cachedGifs[path]; ok {
		return g
	}
	file, err := os.Open(path)
	if err != nil {
		log.Panicf("failed to open gif from path %s: %v", path, err)
	}
	defer file.Close()

	g, err := gif.DecodeAll(file)
	if err != nil {
		log.Panicf("failed to decode gif from path %s: %v", path, err)
	}
	cachedGifs[path] = g
	return g
}

type AudioInput struct {
	Path     string
	OffsetMs int
}

func (v *Video) Save(outputPath string) {
	// CONFIGURACIÓN
	// Usamos Join para que el OS decida la estructura, luego ToSlash para FFmpeg
	framesDir := "frames"
	framePattern := filepath.ToSlash(filepath.Join(framesDir, "frame-%d.png"))

	filterScriptFile := "ffmpeg_filter_script.txt"
	framerate := "18"

	audios := []AudioInput{
		{"assets/sound/sfx-bip.wav", 500},
		// {"sfx/grito.wav", 1200},
		// En Windows esto podría venir como "sfx\\algo.mp3", ToSlash lo arreglará
	}

	// 1. ARGUMENTOS BASE
	args := []string{
		"-y",
		"-framerate", framerate,
		"-i", framePattern, // FFmpeg prefiere frames/frame-%d.png incluso en Windows
	}

	// 2. CONSTRUIR FILTRO Y LISTA DE INPUTS
	var filterBuilder strings.Builder
	var audioTags []string

	for i, audio := range audios {
		// TRUCO CROSS-PLATFORM:
		// filepath.ToSlash asegura que en Windows "carpeta\archivo.mp3"
		// se convierta en "carpeta/archivo.mp3". FFmpeg es más feliz así.
		cleanPath := filepath.ToSlash(audio.Path)

		args = append(args, "-i", cleanPath)

		inputIndex := i + 1
		outTag := fmt.Sprintf("a%d", i)
		audioTags = append(audioTags, outTag)

		// Escribimos el script. Usamos \n, que funciona en Windows y Linux para FFmpeg.
		line := fmt.Sprintf("[%d:a]adelay=%d|%d[%s];\n", inputIndex, audio.OffsetMs, audio.OffsetMs, outTag)
		filterBuilder.WriteString(line)
	}

	// 3. MEZCLA FINAL
	for _, tag := range audioTags {
		fmt.Fprintf(&filterBuilder, "[%s]", tag)
	}
	fmt.Fprintf(&filterBuilder, "amix=inputs=%d:dropout_transition=0:normalize=0[outa]", len(audios))

	// 4. GUARDAR SCRIPT
	if err := os.WriteFile(filterScriptFile, []byte(filterBuilder.String()), 0644); err != nil {
		panic(err)
	}

	// 5. ARGUMENTOS FINALES
	args = append(args,
		"-filter_complex_script", filterScriptFile,
		"-map", "0:v",
		"-map", "[outa]",
		"-c:v", "libx264",
		"-pix_fmt", "yuv420p",
		"-c:a", "aac",
		outputPath,
	)

	// 6. EJECUTAR
	// Go buscará "ffmpeg.exe" en Windows y "ffmpeg" en Linux automáticamente
	cmd := exec.Command("ffmpeg", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Println("Ejecutando en OS:", os.Getenv("GOOS")) // Solo por curiosidad
	if err := cmd.Run(); err != nil {
		fmt.Printf("Error: Asegúrate de tener FFmpeg instalado y en el PATH.\n%v\n", err)
		return
	}

	fmt.Println("¡Éxito! Video renderizado.")
}

func (v *Video) GetFrameFromElapsedTime(gifToDraw *gif.GIF, timeElapsed float64, loop bool) (*image.Paletted, bool) {
	if len(gifToDraw.Image) == 0 {
		return nil, false
	}

	if !loop {
		cumulative := 0
		for i, frame := range gifToDraw.Image {
			cumulative += gifToDraw.Delay[i] * 10
			if int(timeElapsed) < cumulative {
				return frame, true
			}

		}
		return nil, false
	}
	totalDuration := 0
	for _, delay := range gifToDraw.Delay {
		totalDuration += delay * 10
	}
	if totalDuration == 0 {
		return nil, false
	}
	effectiveTime := int(timeElapsed) % totalDuration
	cumulative := 0
	for i, delay := range gifToDraw.Delay {
		cumulative += delay * 10
		if cumulative >= effectiveTime {
			return gifToDraw.Image[i], true
		}
	}
	return gifToDraw.Image[0], true
}
