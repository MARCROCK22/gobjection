package main

import (
	"fmt"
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
	start := time.Now()
	for i := range 1 {
		wg.Add(1)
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
		video := video.Video{
			FPS:        18,
			OutputFile: "output.mp4",
			FramesDir:  dirPath,
			Messages: []video.Message{
				{
					UserId:   "1",
					Username: "User1",
					Content:  "320x5502320x5502320x5502320x5502320x5502320x5502320x5502320x5502",
				},
			},
		}
		go func() {
			defer wg.Done()
			video.Create()
		}()
	}
	wg.Wait()
	elapsed := time.Since(start)
	fmt.Printf("Video created in %s\n", elapsed)
}
