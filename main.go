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
	start := time.Now()
	for i := range 1 {
		wg.Add(1)
		dirPath := fmt.Sprintf("frames_%d", i)
		os.RemoveAll(dirPath)
		os.Mkdir(dirPath, 0755)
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
