package video

import (
	"fmt"
	"gobjection/act"
	"gobjection/animation"
	"gobjection/characters"
	"gobjection/constants"
	"gobjection/global"
	"gobjection/manipulate"
	"gobjection/text"
	"image"
	"image/draw"
	"image/gif"
	"path/filepath"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

func (v *Video) DrawDialog(scene act.Act, index int) error {
	if scene.Kind != act.DialogKind {
		return fmt.Errorf("scene is not a dialog act: %v", scene.Kind)
	}
	if scene.Dialog == nil {
		return fmt.Errorf("scene dialog is nil")
	}

	frameIndex := 0
	side := GetCharacterSide(scene.Dialog.ID)
	var totalTimeElapsed float64
	var timeElapsedInContent float64
	fontFace := v.FontFace(30)

	talkGif, idleGif := v.GetCharacterTalkAndIdleGifs(scene.Dialog.ID)
	parsedRunes := ParseDialogContent(scene.Dialog)

	var textToShow [][]global.ParsedChar
	var state string
	var timeElapsedInGif float64
	var wg sync.WaitGroup
	for {
		runesElapsedTime := GetParsedCharsFromElapsedTime(parsedRunes, timeElapsedInContent)

		if len(runesElapsedTime) != len(parsedRunes) {
			isIdleFrame := parsedRunes[len(runesElapsedTime)].IsIdleFrame
			if isIdleFrame {
				if state != "idle" {
					state = "idle"
					timeElapsedInGif = 0
				}
			} else {
				if state != "talk" {
					state = "talk"
					timeElapsedInGif = 0
				}
			}
		}

		chunkedText := GetLastNPageOfChunk(text.SplitText(fontFace, runesElapsedTime, 480), 3)
		textToShow = chunkedText
		timePerFrame := 1000 / float64(v.FPS)
		totalTimeElapsed += timePerFrame
		timeElapsedInContent += timePerFrame
		timeElapsedInGif += timePerFrame
		var g *gif.GIF
		switch state {
		case "idle":
			g = idleGif
		case "talk":
			g = talkGif
		}
		wg.Add(1)
		go func(actualGif *gif.GIF, fi int, teig float64, tts [][]global.ParsedChar) {
			defer wg.Done()
			base, err := v.CreateSpeakFrameFromGIF(actualGif, teig, side, tts)
			if err != nil {
				panic(err)
			}
			err = v.SaveFrame(base, fi)
			if err != nil {
				panic(fmt.Errorf("failed to save frame: %v", err))
			}
		}(g, frameIndex, timeElapsedInGif, textToShow)
		frameIndex++
		if len(parsedRunes) == len(runesElapsedTime) && timeElapsedInContent >= runesElapsedTime[len(runesElapsedTime)-1].ShowAt {
			break
		}
	}
	wg.Wait()
	return nil
}

func (v *Video) DrawGIF(path string, side string) error {
	if side != "left" && side != "right" {
		return fmt.Errorf("side must be either 'left' or 'right'")
	}

	var actualFrameIndex int

	bg, err := v.getBackgroundBySide(side)
	if err != nil {
		return fmt.Errorf("drawing speak chunk error: %w", err)
	}
	ajBench, err := v.getAjBenchBySide(side)
	if err != nil {
		return fmt.Errorf("drawing speak chunk error: %w", err)
	}

	gifToDraw, err := LoadGif(path)
	if err != nil {
		return fmt.Errorf("failed to load gif: %v", err)
	}

	var wg sync.WaitGroup
	var timeElapsed float64 = 0

	baseRec := image.Rect(0, 0, 512, 384)
	for {
		frame, ok := v.GetFrameFromElapsedTime(gifToDraw, timeElapsed, false)
		if !ok {
			break
		}
		wg.Add(1)
		go func(frameIndex int) {
			defer wg.Done()
			base := image.NewRGBA(baseRec)
			draw.Draw(base, base.Bounds(), bg, image.Point{}, draw.Src)
			draw.Draw(base, base.Bounds(), manipulate.ScaleToSize(frame, baseRec.Dx(), baseRec.Dy()), image.Point{}, draw.Over)
			draw.Draw(base, base.Bounds(), ajBench, image.Point{}, draw.Over)

			err := v.SaveFrame(base, frameIndex)
			if err != nil {
				panic(fmt.Sprintf("failed to save frame: %v", err))
			}
		}(actualFrameIndex)
		actualFrameIndex++
		timeElapsed += 1000 / float64(v.FPS)
	}
	wg.Wait()
	return nil
}

func (v *Video) DrawAnimation(name animation.Animation) error {
	switch name {
	case animation.KlavierGuitar:
		// v.Audios = append(v.Audios, AudioInput{
		// 	At:   v.TotalTimeElapsed,
		// 	Path: filepath.Join(v.CWD(), "assets", "sound", "sfx-guitar.mp3"),
		// })
		return v.DrawGIF(filepath.Join(constants.CWD(), "assets", "characters", "klavier", "klavier-guitars.gif"), "right")
	case animation.GodotCatchSteaming:
		// v.Audios = append(v.Audios, AudioInput{
		// 	At:   v.TotalTimeElapsed,
		// 	Path: filepath.Join(v.CWD(), "assets", "sound", "sfx-slidin-cofe.mp3"),
		// })
		return v.DrawGIF(filepath.Join(constants.CWD(), "tenor.gif"), "right")
	}

	return nil
}

func (v *Video) DrawSpeakChunk(frames *gif.GIF, frameIndex int, timeElapsed float64, side string, chunk [][]global.ParsedChar) error {
	if side != "left" && side != "right" {
		return fmt.Errorf("side must be either 'left' or 'right'")
	}
	base, err := v.CreateSpeakFrameFromGIF(frames, timeElapsed, side, chunk)
	if err != nil {
		return fmt.Errorf("failed to create speak gif frame: %v", err)
	}
	v.SaveFrame(base, frameIndex)
	return nil
}

func (v *Video) CreateSpeakFrameFromGIF(frames *gif.GIF, timeElapsed float64, side string, chunk [][]global.ParsedChar) (image.Image, error) {
	bg, err := v.getBackgroundBySide(side)
	if err != nil {
		return nil, fmt.Errorf("drawing speak chunk error: %w", err)
	}

	ajBench, err := v.getAjBenchBySide(side)
	if err != nil {
		return nil, fmt.Errorf("drawing speak chunk error: %w", err)
	}
	mainBox := v.Images.MainBox

	yIdx := 0

	frame, ok := v.GetFrameFromElapsedTime(frames, timeElapsed, chunk != nil)
	if !ok {
		panic("never should be here")
	}

	baseRec := image.Rect(0, 0, 512, 384)
	base := image.NewRGBA(baseRec)
	draw.Draw(base, base.Bounds(), bg, image.Point{}, draw.Src)
	draw.Draw(base, base.Bounds(), manipulate.ScaleToSize(frame, baseRec.Dx(), baseRec.Dy()), image.Point{}, draw.Over)
	draw.Draw(base, base.Bounds(), ajBench, image.Point{}, draw.Over)

	if chunk == nil {
		return base, nil
	}
	draw.Draw(base, base.Bounds(), mainBox, image.Point{
		Y: -(base.Bounds().Dy() - mainBox.Bounds().Dy()),
	}, draw.Over)

	textHeight := v.FontFace(30).Metrics().Height.Floor()
	for _, line := range chunk {
		y := yIdx*textHeight + 320
		x := 0
		for _, char := range line {
			drawer := &font.Drawer{
				Dst:  base,
				Src:  image.NewUniform(text.RgbaStringToColorRGBA(char.Color)),
				Face: v.FontFace(30),
				Dot: fixed.Point26_6{
					X: fixed.I(18 + x),
					Y: fixed.I(y),
				},
			}
			x += drawer.MeasureString(string(char.Char)).Ceil()
			drawer.DrawString(string(char.Char))
		}
		yIdx++
	}

	return base, nil
}

func (v *Video) GetCharacterTalkAndIdleGifs(id characters.Character) (talkGif *gif.GIF, idleGif *gif.GIF) {
	var talkGifPath string
	var idleGifPath string

	switch id {
	case characters.Phoenix:
		talkGifPath = filepath.Join("phoenix", "phoenix-normal-talk.gif")
		idleGifPath = filepath.Join("phoenix", "phoenix-normal-idle.gif")
	case characters.Klavier:
		talkGifPath = filepath.Join("klavier", "klavier-normal-talk.gif")
		idleGifPath = filepath.Join("klavier", "klavier-normal-idle.gif")
	case characters.Edgeworth:
		talkGifPath = filepath.Join("edgeworth", "edgeworth-normal-talk.gif")
		idleGifPath = filepath.Join("edgeworth", "edgeworth-normal-idle.gif")
	}

	talkGifPath = filepath.Join(constants.CWD(), "assets", "characters", talkGifPath)
	idleGifPath = filepath.Join(constants.CWD(), "assets", "characters", idleGifPath)

	talkGif, err := LoadGif(talkGifPath)
	if err != nil {
		panic(err)
	}

	idleGif, err = LoadGif(idleGifPath)
	if err != nil {
		panic(err)
	}
	return
}
