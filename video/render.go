package video

import (
	"errors"
	"fmt"
	"gobjection/act"
	"gobjection/characters"
	"gobjection/constants"
	"gobjection/manipulate"
	"image"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"sync"
)

type Video struct {
	Audios []AudioInput

	AssignedUsers map[string]characters.Character

	FPS float64

	FramesDir string

	OutputFile string

	// Preloads
	Images struct {
		BgLeft       image.Image
		BgRight      image.Image
		AjBenchLeft  image.Image
		AjBenchRight image.Image
		MainBox      image.Image
	}

	Acts []act.Act
}

func NewVideo() *Video {
	v := &Video{}

	v.Images.BgLeft = manipulate.ScaleToSize(LoadBg("left"), 512, 384)
	v.Images.BgRight = manipulate.ScaleToSize(LoadBg("right"), 512, 384)
	v.Images.AjBenchLeft = manipulate.ScaleToSize(LoadAjBench("left"), 512, 384)
	v.Images.AjBenchRight = manipulate.ScaleToSize(LoadAjBench("right"), 512, 384)
	mainBox := LoadMainBox()
	v.Images.MainBox = manipulate.ScaleToSize(mainBox, 512, mainBox.Bounds().Dy()+30)
	return v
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

	// err := v.DrawAnimation(animation.KlavierGuitar)
	// if err != nil {
	// 	return fmt.Errorf("failed to draw animation: %v", err)
	// }
	// fmt.Printf("\"done\": %v\n", "done")

	var wg sync.WaitGroup

	for index, a := range v.Acts {
		wg.Add(1)
		go func(a act.Act, index int) {
			defer wg.Done()
			switch a.Kind {
			case act.DialogKind:
				err := v.DrawDialog(a, index)
				if err != nil {
					panic(fmt.Errorf("failed to draw dialog: %v", err))
				}
			}
		}(a, index)
	}

	wg.Wait()
	return nil
}

func (v *Video) SaveFrame(img image.Image, frameIndex int) error {
	framePath := filepath.Join(constants.CWD(), v.FramesDir, fmt.Sprintf("frame-%d.png", frameIndex))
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

func (v *Video) getBackgroundBySide(side string) (image.Image, error) {
	switch side {
	case "left":
		return v.Images.BgLeft, nil
	case "right":
		return v.Images.BgRight, nil
	default:
		return nil, errors.New("side must be left or right")
	}
}

func (v *Video) getAjBenchBySide(side string) (image.Image, error) {
	switch side {
	case "left":
		return v.Images.AjBenchLeft, nil
	case "right":
		return v.Images.AjBenchRight, nil
	default:
		return nil, errors.New("side must be left or right")
	}
}

// loadImagesByCharacter loads the background and ajBench images based on the character.
func (v *Video) loadImagesByCharacter(character characters.Character) (bg image.Image, ajBench image.Image, err error) {
	switch character {
	case characters.Edgeworth, characters.Klavier:
		bg = v.Images.BgRight
		ajBench = v.Images.AjBenchRight
	case characters.Phoenix:
		bg = v.Images.BgLeft
		ajBench = v.Images.AjBenchLeft
	default:
		err = fmt.Errorf("unknown character: %d", character)
	}
	return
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
