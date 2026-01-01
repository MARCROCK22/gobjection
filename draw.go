package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/png"
	"log"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/disintegration/imaging"
	"github.com/fogleman/gg"
	"github.com/gofrs/uuid/v5"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
)

const IdleTimeMilliseconds = 2_000

type Video struct {
	id      string
	options VideoOptions
	idx     int
	frames  []DrawFrame
	fps     float64
}

func NewVideo(videoOptions VideoOptions) *Video {
	id, err := uuid.NewV4()
	if err != nil {
		log.Panicf("failed to generate uuid: %v", err)
	}
	return &Video{
		id:      id.String(),
		options: videoOptions,
		fps:     18,
	}
}

func (v *Video) PreCalculate() {
	for _, data := range v.options.Data {
		v.CalculateData(data)
	}
}

func (v *Video) Draw() {
	var framesLength int
	for _, frame := range v.frames {
		v.DrawFrame(frame, framesLength)
		framesLength += frame.framesNeeded
	}
}

func (v *Video) DrawFrame(frame DrawFrame, offsetFramesIndex int) {
	switch frame.Data.Kind {
	case "dialog":
		v.DrawDialogFrame(frame, offsetFramesIndex)
	default:
		log.Panicf("unknown frame kind: %s", frame.Data.Kind)
	}
}

func (v *Video) DrawDialogFrame(frame DrawFrame, offsetFramesIndex int) {
	idx := offsetFramesIndex
	var backgrund image.Image
	var backgrundBench image.Image
	var characterTalkingGif *gif.GIF
	var characterIdleGif *gif.GIF
	var center bool
	_ = characterIdleGif
	switch frame.Data.CharacterName {
	case "phoenix":
		backgrund = LoadImage("assets/bg/bg_left.png", 2)
		characterTalkingGif = LoadGif("assets/characters/phoenix/phoenix-coffee-talk.gif", 2)
		characterIdleGif = LoadGif("assets/characters/phoenix/phoenix-coffee-idle.gif", 2)
		backgrundBench = LoadImage("assets/fg/aj_bench_left.png", 2)
	case "maya":
		backgrund = LoadImage("assets/bg/bg_center.png", 2)
		characterTalkingGif = LoadGif("assets/characters/maya/maya-normal-talk.gif", 2)
		characterIdleGif = LoadGif("assets/characters/maya/maya-normal-idle.gif", 2)
		backgrundBench = LoadImage("assets/fg/witness_stand.png", 2)
		center = true
	case "klavier":
		backgrund = LoadImage("assets/bg/bg_right.png", 2)
		characterTalkingGif = LoadGif("assets/characters/klavier/klavier-normal-talk.gif", 2)
		characterIdleGif = LoadGif("assets/characters/klavier/klavier-normal-idle.gif", 2)
		backgrundBench = LoadImage("assets/fg/aj_bench_right.png", 2)
	default:
		log.Panicf("unknown character name: %s", frame.Data.CharacterName)
	}
	textbox := LoadImage("assets/textbox/mainbox.png", 2)

	maxWorkers := runtime.NumCPU()
	sem := make(chan struct{}, maxWorkers)

	fontBytes := LoadFontBytes("assets/textbox/font/igiari-cyrillic/igiari-cyrillic.ttf")
	parsedFont, err := truetype.Parse(fontBytes)
	if err != nil {
		log.Panicf("failed to parse font: %v", err)
	}

	var timeElapsed float64
	for _, chunk := range frame.ChunkedParsedChar {
		var fullChunkContent strings.Builder
		for _, char := range chunk {
			fullChunkContent.WriteRune(char.Char)
		}
		var currentContent strings.Builder
		var wg sync.WaitGroup
		for ; ; idx++ {
			currentContent.Reset()
			parsedChars := GetParsedCharsFromElapsedTime(chunk, timeElapsed)
			for _, char := range parsedChars {
				currentContent.WriteRune(char.Char)
			}

			frameIdx := idx
			currentContentStr := currentContent.String()
			frameTimeElapsed := timeElapsed

			wg.Go(func() {
				sem <- struct{}{}
				defer func() { <-sem }()
				dc := gg.NewContext(512, 384)
				face := truetype.NewFace(parsedFont, &truetype.Options{
					Size: 30,
				})
				dc.SetFontFace(
					face,
				)
				wrapped := ContentWrap(dc, currentContentStr, 440)

				dc.DrawImage(backgrund, 0, 0)
				frame, ok := v.GetFrameFromElapsedTime(characterTalkingGif, frameTimeElapsed, true)
				if !ok {
					log.Panicf("failed to get character frame at timeElapsed %f", frameTimeElapsed)
				}

				dc.DrawImage(frame, 0, 0)
				if center {
					dc.DrawImageAnchored(backgrundBench, backgrund.Bounds().Dx()/2, 0, 0.5, 0)
				} else {
					dc.DrawImage(backgrundBench, 0, 0)
				}
				dc.DrawImage(textbox, 0, dc.Height()-textbox.Bounds().Dy())

				dc.SetColor(color.White)
				for i, line := range wrapped {
					dc.DrawString(line, 36, 300+float64(i)*30)
				}

				f, err := os.Create(fmt.Sprintf("frames/frame-%d.png", frameIdx))
				if err != nil {
					log.Panicf("error create file: %v", err)
				}
				defer f.Close()

				encoder := png.Encoder{CompressionLevel: png.NoCompression}
				if err := encoder.Encode(f, dc.Image()); err != nil {
					log.Panicf("error encode png: %v", err)
				}
			})

			timeElapsed += 1_000 / v.fps
			if fullChunkContent.String() == currentContent.String() {
				break
			}
		}

		for i := 0; i < int(IdleTimeMilliseconds/(1_000/v.fps)); i++ {
			frameIdx := idx
			currentContentStr := fullChunkContent.String()
			timeElapsedIdle := timeElapsed

			wg.Go(func() {
				sem <- struct{}{}
				defer func() { <-sem }()
				dc := gg.NewContext(512, 384)
				face := truetype.NewFace(parsedFont, &truetype.Options{
					Size: 30,
				})
				dc.SetFontFace(
					face,
				)
				wrapped := ContentWrap(dc, currentContentStr, 440)
				dc.DrawImage(backgrund, 0, 0)
				frame, ok := v.GetFrameFromElapsedTime(characterIdleGif, timeElapsedIdle, true)
				if !ok {
					log.Panicf("failed to get character idle frame at timeElapsed %f", timeElapsedIdle)
				}
				dc.DrawImage(frame, 0, 0)
				if center {
					dc.DrawImageAnchored(backgrundBench, backgrund.Bounds().Dx()/2, 0, 0.5, 0)
				} else {
					dc.DrawImage(backgrundBench, 0, 0)
				}
				dc.DrawImage(textbox, 0, dc.Height()-textbox.Bounds().Dy())
				dc.SetColor(color.White)
				for i, line := range wrapped {
					dc.DrawString(line, 36, 300+float64(i)*30)
				}

				f, err := os.Create(fmt.Sprintf("frames/frame-%d.png", frameIdx))
				if err != nil {
					log.Panicf("error create file: %v", err)
				}
				defer f.Close()

				encoder := png.Encoder{CompressionLevel: png.NoCompression}
				if err := encoder.Encode(f, dc.Image()); err != nil {
					log.Panicf("error encode png: %v", err)
				}
			})

			timeElapsed += 1_000 / v.fps
			idx++
		}
		wg.Wait()
	}
}

func GetParsedCharsFromElapsedTime(parsed []ParsedChar, timeElapsed float64) []ParsedChar {
	var chars []ParsedChar
	for _, char := range parsed {
		if char.ShowAt <= timeElapsed {
			chars = append(chars, char)
		}
	}
	return chars
}

func (v *Video) CalculateData(data Data) {
	switch data.Kind {
	case "dialog":
		v.CalculateDialogFrames(data)
	default:
		log.Panicf("unknown data kind: %s", data.Kind)
	}
}

func (v *Video) CalculateDialogFrames(data Data) {
	dc := gg.NewContext(512, 384)
	dc.SetFontFace(
		LoadFontFace("assets/textbox/font/igiari-cyrillic/igiari-cyrillic.ttf", 30),
	)
	wrapped := ContentWrap(dc, data.Content, 440)

	chunkedTimestamps := ChunkedGetRunesTimestamps(wrapped, 3)
	var dialogTimeMs float64

	dialogTimeMs = float64(len(chunkedTimestamps)) * IdleTimeMilliseconds
	dialogTimeMs += chunkedTimestamps[len(chunkedTimestamps)-1][len(chunkedTimestamps[len(chunkedTimestamps)-1])-1].ShowAt

	for range chunkedTimestamps[1:] {
		dialogTimeMs -= IdleTimeMilliseconds
	}

	framesNeeded := int(math.Ceil((dialogTimeMs/1_000)*v.fps)) - len(chunkedTimestamps) + 1

	v.frames = append(v.frames, DrawFrame{
		Data:              data,
		framesNeeded:      framesNeeded,
		ChunkedParsedChar: chunkedTimestamps,
	})
}

func Chunkify[T any](items []T, chunkSize int) [][]T {
	var chunks [][]T
	for i := 0; i < len(items); i += chunkSize {
		end := min(i+chunkSize, len(items))
		chunks = append(chunks, items[i:end])
	}
	return chunks
}

type ParsedChar struct {
	Char   rune
	ShowAt float64
}

type ParsedContent struct {
	Content string
	ShowAt  float64
}

func GetRunesTimestamps(content string, offSet float64) []ParsedChar {
	// in milliseconds
	speed := 50
	var parsed []ParsedChar
	for i, char := range content {
		if char == '\n' || char == '\t' {
			continue
		}
		parsed = append(parsed, ParsedChar{
			Char:   char,
			ShowAt: float64(i+1)*float64(speed) + offSet,
		})
	}

	return parsed
}

func ChunkedGetRunesTimestamps(content []string, chunkSize int) [][]ParsedChar {
	var runes [][]ParsedChar
	chunked := Chunkify(content, chunkSize)

	var offSet float64
	for _, chunk := range chunked {
		timestamps := GetRunesTimestamps(strings.Join(chunk, ""), offSet)
		offSet = timestamps[len(timestamps)-1].ShowAt + IdleTimeMilliseconds
		runes = append(runes, timestamps)
	}

	return runes
}

func ContentWrap(dc *gg.Context, content string, maxWidth float64) []string {
	runes := []rune(content)
	var lines []string
	var currentLine []rune
	for _, r := range runes {
		currentLine = append(currentLine, r)
		width, _ := dc.MeasureString(string(currentLine))
		if width > maxWidth {
			currentLine = currentLine[:len(currentLine)-1]
			lines = append(lines, string(currentLine))
			currentLine = []rune{r}
		}
	}
	if len(currentLine) > 0 {
		lines = append(lines, string(currentLine))
	}
	return lines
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
