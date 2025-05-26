package video

import (
	"errors"
	"fmt"
	"gobjection/act"
	"gobjection/animation"
	"gobjection/characters"
	"gobjection/manipulate"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type Video struct {
	Audios        []AudioInput
	AssignedUsers map[string]characters.Character
	FPS           float64
	FramesDir     string
	OutputFile    string
	Images        struct {
		bgLeft       image.Image
		bgRight      image.Image
		ajBenchLeft  image.Image
		ajBenchRight image.Image
		mainBox      image.Image
	}
	Acts []act.Act
}

func NewVideo() *Video {
	v := &Video{}
	v.Images.bgLeft = v.LoadBg("left")
	v.Images.bgRight = v.LoadBg("right")
	v.Images.ajBenchLeft = v.LoadAjBench("left")
	v.Images.ajBenchRight = v.LoadAjBench("right")
	v.Images.mainBox = v.LoadMainBox()
	return v
}

func (v *Video) CWD() string {
	cwd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	return cwd
}

func (v *Video) Create() error {
	// err := v.DrawAnimation(animation.KlavierGuitar)
	// if err != nil {
	// 	panic(err)
	// }
	// err = v.DrawAnimation(animation.GodotCatchSteaming)
	// if err != nil {
	// 	panic(err)
	// }
	// for _, message := range v.Messages {
	// 	err := v.DrawMessage(message)
	// 	if err != nil {
	// 		return err
	// 	}
	// }

	err := v.DrawAnimation(animation.KlavierGuitar)
	if err != nil {
		return fmt.Errorf("failed to draw animation: %v", err)
	}
	fmt.Printf("\"done\": %v\n", "done")

	// var wg sync.WaitGroup

	// for _, a := range v.Acts {
	// 	wg.Add(1)
	// 	defer wg.Done()

	// 	switch a.Kind {
	// 	case act.DialogKind:
	// 		// v.DrawDialog(index, *a.Dialog)
	// 	}
	// }

	// wg.Wait()
	return nil
}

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

func (v *Video) LoadImage(imagePath string) (image.Image, error) {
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

func (v *Video) LoadGif(gifPath string) (*gif.GIF, error) {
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

func (v *Video) LoadBg(side string) image.Image {
	bg, err := v.LoadImage(filepath.Join(v.CWD(), "assets", "bg", fmt.Sprintf("bg_%s.png", side)))
	if err != nil {
		panic(fmt.Sprintf("failed to load background image: %v", err))
	}
	return bg
}

func (v *Video) LoadAjBench(side string) image.Image {
	ajBench, err := v.LoadImage(filepath.Join(v.CWD(), "assets", "fg", fmt.Sprintf("aj_bench_%s.png", side)))
	if err != nil {
		panic(fmt.Sprintf("failed to load bench image: %v", err))
	}
	return ajBench
}

func (v *Video) LoadMainBox() image.Image {
	mainBox, err := v.LoadImage(filepath.Join(v.CWD(), "assets", "textbox", "mainbox.png"))
	if err != nil {
		panic(fmt.Sprintf("failed to load main box image: %v", err))
	}
	return mainBox
}

func (v *Video) DrawGif(gifPath string, side string) error {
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

	gifToDraw, err := v.LoadGif(gifPath)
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

func (v *Video) SaveFrame(img image.Image, frameIndex int) error {
	framePath := filepath.Join(v.CWD(), v.FramesDir, fmt.Sprintf("frame-%d.png", frameIndex))
	f, err := os.Create(framePath)
	if err != nil {
		return err
	}
	defer f.Close()

	if err := png.Encode(f, img); err != nil {
		return err
	}
	return nil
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

func (v *Video) DrawAnimation(name animation.Animation) error {
	switch name {
	case animation.KlavierGuitar:
		// v.Audios = append(v.Audios, AudioInput{
		// 	At:   v.TotalTimeElapsed,
		// 	Path: filepath.Join(v.CWD(), "assets", "sound", "sfx-guitar.mp3"),
		// })
		return v.DrawGif(filepath.Join(v.CWD(), "assets", "characters", "klavier", "klavier-guitars.gif"), "right")
	case animation.GodotCatchSteaming:
		// v.Audios = append(v.Audios, AudioInput{
		// 	At:   v.TotalTimeElapsed,
		// 	Path: filepath.Join(v.CWD(), "assets", "sound", "sfx-slidin-cofe.mp3"),
		// })
		return v.DrawGif(filepath.Join(v.CWD(), "tenor.gif"), "right")
	}

	return nil
}

// func (v *Video) AssignedCharacter(userId string) characters.Character {
// 	if v.AssignedUsers == nil {
// 		v.AssignedUsers = make(map[string]characters.Character)
// 	}
// 	chars := []characters.Character{
// 		characters.Edgeworth,
// 		characters.Klavier,
// 		characters.Phoenix,
// 	}
// 	if c, ok := v.AssignedUsers[userId]; ok {
// 		return c
// 	}

// 	random := chars[rand.Intn(len(chars))]

// 	for {
// 		isUnique := true
// 		for _, v := range v.AssignedUsers {
// 			if v == random {
// 				isUnique = false
// 				random = chars[rand.Intn(len(chars))]
// 				break
// 			}
// 		}
// 		if isUnique {
// 			break
// 		}
// 	}
// 	v.AssignedUsers[userId] = random
// 	return random
// }

func (v *Video) FontFace(fontSize float64) font.Face {
	igiariCyrillicFontPath := filepath.Join(v.CWD(), "assets", "textbox", "font", "igiari-cyrillic", "igiari-cyrillic.ttf")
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

func (v *Video) DrawSpeakChunk(frames *gif.GIF, frameIndex int, timeElapsed float64, side string, chunk []string) error {
	bg, err := v.getBackgroundBySide(side)
	if err != nil {
		return fmt.Errorf("drawing speak chunk error: %w", err)
	}
	ajBench, err := v.getAjBenchBySide(side)
	if err != nil {
		return fmt.Errorf("drawing speak chunk error: %w", err)
	}
	mainBox := v.Images.mainBox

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
	defer v.SaveFrame(base, frameIndex)

	if chunk == nil {
		return nil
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
	return nil
}

func (v *Video) getBackgroundBySide(side string) (image.Image, error) {
	switch side {
	case "left":
		return v.Images.bgLeft, nil
	case "right":
		return v.Images.bgRight, nil
	default:
		return nil, errors.New("side must be left or right")
	}
}

func (v *Video) getAjBenchBySide(side string) (image.Image, error) {
	switch side {
	case "left":
		return v.Images.ajBenchLeft, nil
	case "right":
		return v.Images.ajBenchRight, nil
	default:
		return nil, errors.New("side must be left or right")
	}
}

