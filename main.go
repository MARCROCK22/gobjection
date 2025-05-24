package main

import (
	"fmt"
	"gobjection/video"
	"os"
	"sync"
	"time"
)

func main() {
	var wgDirs sync.WaitGroup
	var wgIterations sync.WaitGroup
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
		wgDirs.Add(1)
		go func(i int) {
			defer wgDirs.Done()
			dirPath := fmt.Sprintf("frames/%d", i)
			os.RemoveAll(dirPath)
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

	wgDirs.Wait()

	start := time.Now()
	for i := range iterations {
		wgIterations.Add(1)
		dirPath := fmt.Sprintf("frames/%d", i)
		video := video.Video{
			FPS:        18,
			OutputFile: "output.mp4",
			FramesDir:  dirPath,
			Messages: []video.Message{
				{
					UserId:   "1",
					Username: "User1",
					Content:  "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
				},
				{
					UserId:   "2",
					Username: "User2",
					Content:  "xxxxxxxxxxxxxxxxxxxxxxxxxx",
				},
				{
					UserId:   "3",
					Username: "User3",
					Content:  "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
				},
			},
		}
		go func() {
			defer wgIterations.Done()
			video.Create()
		}()
	}
	wgIterations.Wait()
	elapsed := time.Since(start)
	fmt.Printf("Video created in %s\n", elapsed)
}
