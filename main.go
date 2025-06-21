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
								Line:  "Esto es un ",
								Color: "#ffffffff",
								Speed: 50 * time.Millisecond,
							},
							//arcoiris
							{
								Type:  "message",
								Line:  "a",
								Speed: 50 * time.Millisecond,
								Color: "#ff0000ff",
							},
							{
								Type:  "message",
								Line:  "r",
								Speed: 50 * time.Millisecond,
								Color: "#ff7f00ff",
							},
							{
								Type:  "message",
								Line:  "c",
								Speed: 50 * time.Millisecond,
								Color: "#ffff00ff",
							},
							{
								Type:  "message",
								Line:  "o",
								Speed: 50 * time.Millisecond,
								Color: "#00ff00ff",
							},
							{
								Type:  "message",
								Line:  "i",
								Speed: 50 * time.Millisecond,
								Color: "#0000ffff",
							},
							{
								Type:  "message",
								Line:  "r",
								Speed: 50 * time.Millisecond,
								Color: "#4b0082ff",
							},
							{
								Type:  "message",
								Line:  "i",
								Speed: 50 * time.Millisecond,
								Color: "#9400d3ff",
							},
							{
								Type:  "message",
								Line:  "s",
								Speed: 50 * time.Millisecond,
								Color: "#ff0000ff",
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
