package main

import (
	"fmt"
	"gobjection/act"
	"gobjection/characters"
	"gobjection/video"
	"os"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	err := os.Mkdir("frames", 0755)
	if err != nil {
		if os.IsExist(err) {
		} else {
			fmt.Println("Error creating directory:", err)
			return
		}
	}

	iterations := 1
	for i := range iterations {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			dirPath := fmt.Sprintf("frames/%d", i)
			// err := os.RemoveAll(dirPath)
			// if err != nil {
			// 	fmt.Println("Error removing directory:", err)
			// 	return
			// }
			err = os.Mkdir(dirPath, 0755)
			if err != nil {
				if os.IsExist(err) {
				} else {
					fmt.Println("Error creating directory:", err)
					return
				}
			}
		}(i)
	}
	wg.Wait()

	start := time.Now()
	for i := range iterations {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			dirPath := fmt.Sprintf("frames/%d", i)
			v := video.NewVideo()
			v.FPS = 18
			v.OutputFile = "output.mp4"
			v.FramesDir = dirPath
			v.Acts = []act.Act{
				{
					Kind: act.DialogKind,
					Dialog: &act.Dialog{
						ID:   characters.Phoenix,
						Name: "marcrock22",
						Content: []act.DialogContent{
							{
								Type:  "message",
								Line:  "Hello, world! This is a test message for the video rendering process.",
								Color: "#ffffffff",
								Speed: 50 * time.Millisecond,
							},
							{
								Type:  "message",
								Line:  ".",
								Color: "#ff0000ff",
								Delay: 500 * time.Millisecond,
							}, {
								Type:  "message",
								Line:  ".",
								Color: "#ffff00ff",
								Delay: 500 * time.Millisecond,
							}, {
								Type:  "message",
								Line:  ".",
								Color: "#ff00ffff",
								Delay: 500 * time.Millisecond,
							},
							{
								Delay: time.Second * 2,
								Type:  "message",
								Line:  "Let's see how this works with multiple frames and characters.",
								Color: "#ffffffff",
								Speed: 50 * time.Millisecond,
							},
						},
					},
				},
			}
			err := v.Create()
			if err != nil {
				fmt.Println("Error creating video:", err)
			}
		}(i)
	}
	wg.Wait()
	elapsed := time.Since(start)
	fmt.Printf("Video created in %s\n", elapsed)
}
