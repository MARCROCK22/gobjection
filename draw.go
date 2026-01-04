package main

import (
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"log"
	"math"
	"os"
	"runtime"
	"strings"
	"sync"

	"github.com/fogleman/gg"
	"github.com/gofrs/uuid/v5"
	"github.com/golang/freetype/truetype"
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
	case "animation":
		v.DrawAnimationFrame(frame, offsetFramesIndex)
	default:
		log.Panicf("unknown frame kind: %s", frame.Data.Kind)
	}
}

func (v *Video) GetCommonFrameAssets(frame DrawFrame) (background image.Image, backgroundBench image.Image, characterTalkingGif *gif.GIF, characterIdleGif *gif.GIF, center bool) {
	switch frame.Data.CharacterName {
	case "phoenix":
		background = LoadImage("assets/bg/bg_left.png", 2)
		characterTalkingGif = LoadGif("assets/characters/phoenix/phoenix-coffee-talk.gif", 2)
		characterIdleGif = LoadGif("assets/characters/phoenix/phoenix-coffee-idle.gif", 2)
		backgroundBench = LoadImage("assets/fg/aj_bench_left.png", 2)
	case "maya":
		background = LoadImage("assets/bg/bg_center.png", 2)
		characterTalkingGif = LoadGif("assets/characters/maya/maya-normal-talk.gif", 2)
		characterIdleGif = LoadGif("assets/characters/maya/maya-normal-idle.gif", 2)
		backgroundBench = LoadImage("assets/fg/witness_stand.png", 2)
		center = true
	case "klavier":
		background = LoadImage("assets/bg/bg_right.png", 2)
		characterTalkingGif = LoadGif("assets/characters/klavier/klavier-normal-talk.gif", 2)
		characterIdleGif = LoadGif("assets/characters/klavier/klavier-normal-idle.gif", 2)
		backgroundBench = LoadImage("assets/fg/aj_bench_right.png", 2)
	default:
		log.Panicf("unknown character name: %s", frame.Data.CharacterName)
	}

	return background, backgroundBench, characterTalkingGif, characterIdleGif, center
}

func (v *Video) DrawAnimationFrame(frame DrawFrame, offsetFramesIndex int) {
	idx := offsetFramesIndex
	var animationGif *gif.GIF
	switch frame.Data.AnimationName {
	case "klavier-guitar":
		animationGif = LoadGif("assets/characters/klavier/klavier-guitars.gif", 2)
	default:
		log.Panicf("unknown animation name: %s", frame.Data.AnimationName)
	}

	background, backgroundBench, _, _, center := v.GetCommonFrameAssets(frame)

	var wg sync.WaitGroup
	maxWorkers := runtime.NumCPU()
	sem := make(chan struct{}, maxWorkers)
	var timeElapsed float64
	for range frame.framesNeeded {
		frameIdx := idx
		timeElapsedFrame := timeElapsed
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()

			frame, ok := v.GetFrameFromElapsedTime(animationGif, timeElapsedFrame, true)
			if !ok {
				log.Panicf("failed to get animation frame at timeElapsed %f", timeElapsedFrame)
			}

			dc := gg.NewContext(512, 384)
			dc.DrawImage(background, 0, 0)
			dc.DrawImage(frame, 0, 0)
			if center {
				dc.DrawImageAnchored(backgroundBench, background.Bounds().Dx()/2, 0, 0.5, 0)
			} else {
				dc.DrawImage(backgroundBench, 0, 0)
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

func (v *Video) DrawDialogFrame(frame DrawFrame, offsetFramesIndex int) {
	idx := offsetFramesIndex
	background, backgroundBench, characterTalkingGif, characterIdleGif, center := v.GetCommonFrameAssets(frame)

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
				frame, ok := v.GetFrameFromElapsedTime(characterTalkingGif, frameTimeElapsed, true)
				if !ok {
					log.Panicf("failed to get character frame at timeElapsed %f", frameTimeElapsed)
				}

				dc := gg.NewContext(512, 384)
				face := truetype.NewFace(parsedFont, &truetype.Options{
					Size: 30,
				})
				dc.SetFontFace(
					face,
				)
				wrapped := ContentWrap(dc, currentContentStr, 440)
				dc.DrawImage(background, 0, 0)
				dc.DrawImage(frame, 0, 0)
				if center {
					dc.DrawImageAnchored(backgroundBench, background.Bounds().Dx()/2, 0, 0.5, 0)
				} else {
					dc.DrawImage(backgroundBench, 0, 0)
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
				frame, ok := v.GetFrameFromElapsedTime(characterIdleGif, timeElapsedIdle, true)
				if !ok {
					log.Panicf("failed to get character idle frame at timeElapsed %f", timeElapsedIdle)
				}

				dc := gg.NewContext(512, 384)
				face := truetype.NewFace(parsedFont, &truetype.Options{
					Size: 30,
				})
				dc.SetFontFace(
					face,
				)

				wrapped := ContentWrap(dc, currentContentStr, 440)
				dc.DrawImage(background, 0, 0)
				dc.DrawImage(frame, 0, 0)
				if center {
					dc.DrawImageAnchored(backgroundBench, background.Bounds().Dx()/2, 0, 0.5, 0)
				} else {
					dc.DrawImage(backgroundBench, 0, 0)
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
	case "animation":
		v.CalculateAnimationFrames(data)
	default:
		log.Panicf("unknown data kind: %s", data.Kind)
	}
}

func (v *Video) CalculateAnimationFrames(data Data) {
	var gifPath string
	switch data.AnimationName {
	case "klavier-guitar":
		gifPath = "assets/characters/klavier/klavier-guitars.gif"
	default:
		log.Panicf("unknown animation name: %s", data.AnimationName)
	}

	animationGif := LoadGif(gifPath, 2)
	totalDurationMs := 0

	for _, delay := range animationGif.Delay {
		totalDurationMs += delay * 10
	}

	framesNeeded := int(math.Ceil((float64(totalDurationMs) / 1_000) * v.fps))
	fmt.Printf("framesNeeded: %v\n", framesNeeded)
	v.frames = append(v.frames, DrawFrame{
		Data:         data,
		framesNeeded: framesNeeded,
	})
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
		width, _ := dc.MeasureString(strings.TrimLeft(string(currentLine), " "))
		if width > maxWidth {
			currentLine = currentLine[:len(currentLine)-1]
			lines = append(lines, strings.TrimLeft(string(currentLine), " "))
			currentLine = []rune{r}
		}
	}
	if len(currentLine) > 0 {
		lines = append(lines, strings.TrimLeft(string(currentLine), " "))
	}
	return lines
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
