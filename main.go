package main

import (
	"fmt"
	"objection_engine/video"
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
		os.Mkdir(dirPath, 0755)
		video := video.Video{
			FPS:        18,
			OutputFile: "output.mp4",
			FramesDir:  dirPath,
		}
		go func() {
			defer wg.Done()
			video.Create()
		}()
		// fmt.Println(video)
	}
	wg.Wait()
	elapsed := time.Since(start)
	fmt.Printf("Video created in %s\n", elapsed)
}
