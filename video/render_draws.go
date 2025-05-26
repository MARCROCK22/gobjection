package video

import (
	"fmt"
	"gobjection/animation"
	"gobjection/manipulate"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"path/filepath"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// func (v *Video) DrawDialog(index int, dialog act.Dialog) {
// 	var bg image.Image
// 	var ajBench image.Image
// 	var frameIndex int
// 	var timeElapsed float64
// 	mainBox := v.Images.mainBox

// 	switch dialog.ID {
// 	case characters.Edgeworth, characters.Klavier:
// 		bg = v.Images.bgRight
// 		ajBench = v.Images.ajBenchRight
// 		// gender = "male"
// 	case characters.Phoenix:
// 		bg = v.Images.bgLeft
// 		ajBench = v.Images.ajBenchLeft
// 		// gender = "male"
// 	}

// 	var fullText string
// 	for _, content := range dialog.Content {
// 		switch content.Type {
// 		case "video":
// 			switch content.Effect {
// 			case "clear_textbox":
// 				fullText = ""
// 			}
// 		case "message":
// 			for {
// 				timeElapsed += 1000 / v.FPS
// 			}
// 		}
// 	}
// }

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

	// Preloads for a faster algorithm
	baseRec := image.Rect(0, 0, 512, 384)
	prescaledBg := manipulate.ScaleToSize(bg, baseRec.Dx(), baseRec.Dy())
	prescaledBench := manipulate.ScaleToSize(ajBench, baseRec.Dx(), baseRec.Dy())

	var wg sync.WaitGroup
	var timeElapsed float64 = 0

	for {
		frame, ok := v.GetFrameFromElapsedTime(gifToDraw, timeElapsed, false)
		if !ok {
			break
		}
		wg.Add(1)
		go func(frameIndex int) {
			defer wg.Done()
			base := image.NewRGBA(baseRec)
			draw.Draw(base, base.Bounds(), prescaledBg, image.Point{}, draw.Src)
			draw.Draw(base, base.Bounds(), manipulate.ScaleToSize(frame, baseRec.Dx(), baseRec.Dy()), image.Point{}, draw.Over)
			draw.Draw(base, base.Bounds(), prescaledBench, image.Point{}, draw.Over)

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
		return v.DrawGIF(filepath.Join(CWD(), "assets", "characters", "klavier", "klavier-guitars.gif"), "right")
	case animation.GodotCatchSteaming:
		// v.Audios = append(v.Audios, AudioInput{
		// 	At:   v.TotalTimeElapsed,
		// 	Path: filepath.Join(v.CWD(), "assets", "sound", "sfx-slidin-cofe.mp3"),
		// })
		return v.DrawGIF(filepath.Join(CWD(), "tenor.gif"), "right")
	}

	return nil
}

func (v *Video) DrawSpeakChunk(frames *gif.GIF, frameIndex int, timeElapsed float64, side string, chunk []string) error {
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

func (v *Video) CreateSpeakFrameFromGIF(frames *gif.GIF, timeElapsed float64, side string, chunk []string) (image.Image, error) {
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

	// Preloads for a faster algorithm
	baseRec := image.Rect(0, 0, 512, 384)
	prescaledBg := manipulate.ScaleToSize(bg, baseRec.Dx(), baseRec.Dy())
	prescaledBench := manipulate.ScaleToSize(ajBench, baseRec.Dx(), baseRec.Dy())
	prescaledBox := manipulate.ScaleToSize(mainBox, baseRec.Bounds().Dx(), mainBox.Bounds().Dy()+30)

	frame, ok := v.GetFrameFromElapsedTime(frames, timeElapsed, chunk != nil)
	if !ok {
		panic("never should be here")
	}

	base := image.NewRGBA(baseRec)
	draw.Draw(base, base.Bounds(), prescaledBg, image.Point{}, draw.Src)
	draw.Draw(base, base.Bounds(), manipulate.ScaleToSize(frame, baseRec.Dx(), baseRec.Dy()), image.Point{}, draw.Over)
	draw.Draw(base, base.Bounds(), prescaledBench, image.Point{}, draw.Over)

	if chunk == nil {
		return base, nil
	}
	draw.Draw(base, base.Bounds(), prescaledBox, image.Point{
		Y: -(base.Bounds().Dy() - mainBox.Bounds().Dy() - 30),
	}, draw.Over)

	textHeight := v.FontFace(30).Metrics().Height.Floor()
	for _, line := range chunk {
		y := yIdx*textHeight + 320
		drawer := &font.Drawer{
			Dst:  base,
			Src:  image.NewUniform(color.White),
			Face: v.FontFace(30),
			Dot: fixed.Point26_6{
				X: fixed.I(18),
				Y: fixed.I(y),
			},
		}
		drawer.DrawString(line)
		yIdx++
	}

	return base, nil
}
