package video

import (
	"fmt"
	"gobjection/animation"
	"gobjection/characters"
	"gobjection/manipulate"
	"gobjection/text"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/png"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type Video struct {
	TotalTimeElapsed float64
	FrameIndex       int
	Audios           []AudioInput
	AssignedUsers    map[string]characters.Character
	Messages         []Message
	FPS              int
	FramesDir        string
	OutputFile       string
}

func (v *Video) CWD() string {
	cwd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	return cwd
}

func (v *Video) Create() {
	// err := v.DrawAnimation(animation.KlavierGuitar)
	// if err != nil {
	// 	panic(err)
	// }
	// err = v.DrawAnimation(animation.GodotCatchSteaming)
	// if err != nil {
	// 	panic(err)
	// }
	for _, message := range v.Messages {
		err := v.DrawMessage(message)
		if err != nil {
			panic(err)
		}
	}

	// create video
}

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

// New task to generate a frame.
type FrameTask struct {
	Frame       image.Image
	Bg          image.Image
	AjBench     image.Image
	OutputIndex int
}

func (v *Video) DrawGif(gifPath string, side string) error {
	if side != "left" && side != "right" {
		return fmt.Errorf("side must be either 'left' or 'right'")
	}

	bg := v.LoadBg(side)
	ajBench := v.LoadAjBench(side)
	gifToDraw, err := v.LoadGif(gifPath)
	if err != nil {
		return fmt.Errorf("failed to load gif: %v", err)
	}

	var mu sync.Mutex
	var totalTimeElapsed float64 = 0
	var currentOutputFrameIndex int = 0

	estimatedTotalTasks := len(gifToDraw.Image) * 2 // aprox
	if estimatedTotalTasks == 0 {
		estimatedTotalTasks = 1
	}
	taskCh := make(chan FrameTask, estimatedTotalTasks)

	errorCh := make(chan error, 1)
	numWorkers := runtime.NumCPU()
	var wg sync.WaitGroup

	for i := range numWorkers {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for task := range taskCh {
				base := image.NewRGBA(image.Rect(0, 0, 512, 384))
				draw.Draw(base, base.Bounds(), manipulate.ScaleToSize(task.Bg, 512, 384), image.Point{}, draw.Src)
				draw.Draw(base, base.Bounds(), manipulate.ScaleToSize(task.Frame, 512, 384), image.Point{}, draw.Over)
				draw.Draw(base, base.Bounds(), manipulate.ScaleToSize(task.AjBench, 512, 384), image.Point{}, draw.Over)

				err := v.SaveFrame(base, task.OutputIndex)
				if err != nil {
					select {
					case errorCh <- fmt.Errorf("worker %d failed to save frame %d: %v", workerID, task.OutputIndex, err):
					default:
					}
					return
				}
			}
		}(i)
	}

	go func() {
		defer close(taskCh)
		for {
			frame, ok := v.GetFrameFromElapsedTime(gifToDraw, totalTimeElapsed, false)
			if !ok {
				break
			}

			task := FrameTask{
				Frame:       frame,
				Bg:          bg,
				AjBench:     ajBench,
				OutputIndex: currentOutputFrameIndex,
			}
			taskCh <- task

			mu.Lock()
			v.FrameIndex = currentOutputFrameIndex
			totalTimeElapsed += 1000 / float64(v.FPS)
			currentOutputFrameIndex++
			mu.Unlock()
		}
	}()
	wg.Wait()

	// Checking for errors in the pool
	select {
	case err := <-errorCh:
		return err
	default: // If there is no error, continue
	}

	mu.Lock()
	v.TotalTimeElapsed += totalTimeElapsed
	mu.Unlock()

	return nil
}

func (v *Video) SaveFrame(img *image.RGBA, frameIndex int) error {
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
		v.Audios = append(v.Audios, AudioInput{
			At:   v.TotalTimeElapsed,
			Path: filepath.Join(v.CWD(), "assets", "sound", "sfx-guitar.mp3"),
		})
		return v.DrawGif(filepath.Join(v.CWD(), "assets", "characters", "klavier", "klavier-guitars.gif"), "right")
	case animation.GodotCatchSteaming:
		v.Audios = append(v.Audios, AudioInput{
			At:   v.TotalTimeElapsed,
			Path: filepath.Join(v.CWD(), "assets", "sound", "sfx-slidin-cofe.mp3"),
		})
		return v.DrawGif(filepath.Join(v.CWD(), "assets", "characters", "_godot", "godot-catch steaming.gif"), "right")
	}

	return nil
}

func (v *Video) AssignedCharacter(userId string) characters.Character {
	if v.AssignedUsers == nil {
		v.AssignedUsers = make(map[string]characters.Character)
	}
	chars := []characters.Character{
		characters.Edgeworth,
		characters.Klavier,
		characters.Phoenix,
	}
	if c, ok := v.AssignedUsers[userId]; ok {
		return c
	}

	random := chars[rand.Intn(len(chars))]

	for {
		isUnique := true
		for _, v := range v.AssignedUsers {
			if v == random {
				isUnique = false
				random = chars[rand.Intn(len(chars))]
				break
			}
		}
		if isUnique {
			break
		}
	}
	v.AssignedUsers[userId] = random
	return random
}

func (v *Video) FontFace() font.Face {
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
		Size:    30,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		panic(fmt.Errorf("failed to create font face: %v", err))
	}
	return face
}

func (v *Video) DrawSpeak(message Message) error {
	face := v.FontFace()
	splitted := text.SplitText(face, message.Content, 480)
	chunks := text.Chunk(splitted, 3)
	for _, chunk := range chunks {
		err := v.DrawSpeakChunk(message, "neutral", chunk)
		if err != nil {
			return fmt.Errorf("failed to draw speak chunk: %v", err)
		}
	}
	return nil
}

func (v *Video) DrawSpeakChunk(message Message, emotion string, chunk []string) error {
	char := v.AssignedCharacter(message.UserId)
	var side string
	// var gender string

	switch char {
	case characters.Edgeworth, characters.Klavier:
		side = "right"
		// gender = "male"
	case characters.Phoenix:
		side = "left"
		// gender = "male"
	}

	var characterFramesTalking *gif.GIF
	// var characterFramesIdle *gif.GIF
	var err error

	switch char {
	case characters.Edgeworth:
		switch emotion {
		case "neutral":
			characterFramesTalking, err = v.LoadGif(filepath.Join(v.CWD(), "assets", "characters", "edgeworth", "edgeworth-normal-talk.gif"))
			if err != nil {
				return fmt.Errorf("failed to load edgeworth talking gif: %v", err)
			}
			// characterFramesIdle, err = v.LoadGif(filepath.Join(v.CWD(), "assets", "characters", "edgeworth", "edgeworth-normal-idle.gif"))
			// if err != nil {
			// 	return fmt.Errorf("failed to load edgeworth idle gif: %v", err)
			// }
		}
	case characters.Klavier:
		switch emotion {
		case "neutral":
			characterFramesTalking, err = v.LoadGif(filepath.Join(v.CWD(), "assets", "characters", "klavier", "klavier-normal-talk.gif"))
			if err != nil {
				return fmt.Errorf("failed to load klavier talking gif: %v", err)
			}
			// characterFramesIdle, err = v.LoadGif(filepath.Join(v.CWD(), "assets", "characters", "klavier", "klavier-normal-idle.gif"))
			// if err != nil {
			// 	return fmt.Errorf("failed to load klavier idle gif: %v", err)
			// }
		}
	case characters.Phoenix:
		switch emotion {
		case "neutral":
			characterFramesTalking, err = v.LoadGif(filepath.Join(v.CWD(), "assets", "characters", "phoenix", "phoenix-normal-talk.gif"))
			if err != nil {
				return fmt.Errorf("failed to load phoenix talking gif: %v", err)
			}
			// characterFramesIdle, err = v.LoadGif(filepath.Join(v.CWD(), "assets", "characters", "phoenix", "phoenix-normal-idle.gif"))
			// if err != nil {
			// 	return fmt.Errorf("failed to load phoenix idle gif: %v", err)
			// }
		}
	}
	// mainBox := v.LoadMainBox()
	bg := v.LoadBg(side)
	ajBench := v.LoadAjBench(side)
	mainBox := v.LoadMainBox()

	startedAt := v.TotalTimeElapsed
	milisecondsPerChar := 50
	yIdx := 0

	// allChars := strings.Join(chunk, " ")

	var wg sync.WaitGroup
	for _, line := range chunk {
		for {
			diff := v.TotalTimeElapsed - float64(startedAt)
			charsLength := math.Floor(diff / float64(milisecondsPerChar))
			if charsLength > float64(len(line)) {
				break
			}
			wg.Add(1)
			go func(frameIndex int, yIndex int, timeElapsed float64) {
				defer wg.Done()
				frame, ok := v.GetFrameFromElapsedTime(characterFramesTalking, timeElapsed, true)
				if !ok {
					panic("never should be here")
				}
				base := image.NewRGBA(image.Rect(0, 0, 512, 384))
				draw.Draw(base, base.Bounds(), manipulate.ScaleToSize(bg, 512, 384), image.Point{}, draw.Src)
				draw.Draw(base, base.Bounds(), manipulate.ScaleToSize(frame, 512, 384), image.Point{}, draw.Over)
				draw.Draw(base, base.Bounds(), manipulate.ScaleToSize(ajBench, 512, 384), image.Point{}, draw.Over)
				draw.Draw(base, base.Bounds(), manipulate.ScaleToSize(mainBox, base.Bounds().Dx(), mainBox.Bounds().Dy()+30), image.Point{
					Y: -(base.Bounds().Dy() - mainBox.Bounds().Dy() - 30),
				}, draw.Over)

				textHeight := v.FontFace().Metrics().Height.Floor()
				y := yIndex*textHeight + 320
				drawer := &font.Drawer{
					Dst:  base,
					Src:  image.NewUniform(color.White),
					Face: v.FontFace(),
					Dot: fixed.Point26_6{
						X: fixed.I(18),
						Y: fixed.I(y),
					},
				}
				drawer.DrawString(line[0:int(charsLength)])

				beforeLines := chunk[:yIndex]
				for i, beforeLine := range beforeLines {
					beforeTextHeight := v.FontFace().Metrics().Height.Floor()
					beforeY := i*beforeTextHeight + 320
					beforeDrawer := &font.Drawer{
						Dst:  base,
						Src:  image.NewUniform(color.White),
						Face: v.FontFace(),
						Dot: fixed.Point26_6{
							X: fixed.I(18),
							Y: fixed.I(beforeY),
						},
					}
					beforeDrawer.DrawString(beforeLine)
				}
				v.SaveFrame(base, frameIndex)
			}(v.FrameIndex, yIdx, v.TotalTimeElapsed)
			v.FrameIndex++
			v.TotalTimeElapsed += 1000 / float64(v.FPS)
		}
		wg.Wait()
		startedAt = v.TotalTimeElapsed
		yIdx++
	}
	return nil
}

func (v *Video) DrawMessage(message Message) error {
	err := v.DrawSpeak(message)
	if err != nil {
		return err
	}
	return nil
}
