package video

import (
	"fmt"
	"image"
	"image/draw"
	"image/gif"
	"image/png"
	"objection_engine/animation"
	"os"
	"path/filepath"
	"sync"
)

type Video struct {
	TotalTimeElapsed float64
	//FrameIndex       int
	Audios           []AudioInput
	AssignedUsers    []map[string]int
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
	err := v.DrawAnimation(animation.KlavierGuitar)
	if err != nil {
		panic(err)
	}
	// for _, message := range v.Messages {
	// 	err := v.DrawMessage(message)
	// 	if err != nil {
	// 		panic(err)
	// 	}
	// }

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

func (v *Video) DrawGif(gifPath string, side string) error {
	if side != "left" && side != "right" {
		return fmt.Errorf("side must be either 'left' or 'right'")
	}
	gifFile, err := os.Open(gifPath)
	if err != nil {
		return fmt.Errorf("failed to open gif file: %v", err)
	}
	bg, err := v.LoadImage(filepath.Join(v.CWD(), "assets", "bg", fmt.Sprintf("bg_%s.png", side)))
	if err != nil {
		return fmt.Errorf("failed to load background image: %v", err)
	}
	ajBench, err := v.LoadImage(filepath.Join(v.CWD(), "assets", "fg", fmt.Sprintf("aj_bench_%s.png", side)))
	if err != nil {
		return fmt.Errorf("failed to load background image: %v", err)
	}
	gitToDraw, err := gif.DecodeAll(gifFile)
	if err != nil {
		return fmt.Errorf("failed to decode gif: %v", err)
	}

	var timeElapsed float64 = 0
	var wg sync.WaitGroup
	frameIndex := 0
	for {
		frame, ok := v.GetFrameFromElapsedTime(gitToDraw, timeElapsed, false)
		if !ok {
			break
		}
		base := image.NewRGBA(image.Rect(0, 0, 512, 384))
		draw.Draw(base, base.Bounds(), v.ScaleToSize(bg, 512, 384), image.Point{}, draw.Src)
		draw.Draw(base, base.Bounds(), v.ScaleToSize(frame, 512, 384), image.Point{}, draw.Over)
		draw.Draw(base, base.Bounds(), v.ScaleToSize(ajBench, 512, 384), image.Point{}, draw.Over)
		wg.Add(1)
		// TODO: Falta manejar el error de manera correcta, pero un frame malo no bloquea al resto de frames buenos.
		go func(frameIndex int) {
			err := v.SaveFrame(base, frameIndex)
			if err != nil {
				fmt.Printf("failed to save frame: %v\n", err)
			}
			wg.Done()
		}(frameIndex)
		frameIndex += 1
		timeElapsed += 1000 / float64(v.FPS)
	}
	wg.Wait()
	v.TotalTimeElapsed += timeElapsed
	return nil
}

// ScaleToSize original.
// func (v *Video) ScaleToSize(src image.Image, width, height int) *image.RGBA {
// 	dst := image.NewRGBA(image.Rect(0, 0, width, height))
// 	srcBounds := src.Bounds()
// 	dx := srcBounds.Dx()
// 	dy := srcBounds.Dy()
// 	for y := range height {
// 		for x := range width {		
// 			srcX := int(float64(x) * float64(dx) / float64(width))
// 			srcY := int(float64(y) * float64(dy) / float64(height))
// 			dst.Set(x, y, src.At(srcX, srcY))
// 		}
// 	}
// 	return dst
// }

func (v *Video) ScaleToSize(src image.Image, width, height int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	srcBounds := src.Bounds()
	dx := srcBounds.Dx()
	dy := srcBounds.Dy()

	numWorkers := 8
	if height < numWorkers {
		numWorkers = height
	}

	var wg sync.WaitGroup
	linesPerWorker := height / numWorkers

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			startY := workerID * linesPerWorker
			endY := startY + linesPerWorker
			if workerID == numWorkers-1 {
				endY = height
			}

			for y := startY; y < endY; y++ {
				for x := 0; x < width; x++ {
					srcX := int(float64(x) * float64(dx) / float64(width))
					srcY := int(float64(y) * float64(dy) / float64(height))
					dst.Set(x, y, src.At(srcX, srcY))
				}
			}
		}(i)
	}

	wg.Wait()
	return dst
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
		return v.DrawGif(filepath.Join(v.CWD(), "assets", "characters", "klavier", "klavier-guitars.gif"), "right")
	}

	return nil
}

func (v *Video) DrawMessage(message Message) error {
	return nil
}
