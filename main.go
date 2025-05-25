package main

import (
	"fmt"
	"gobjection/act"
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
				{},
			}
			err := v.Create()
			if err != nil {
				fmt.Println("Error creating video:", err)
				return
			}
		}(i)
	}
	wg.Wait()
	elapsed := time.Since(start)
	fmt.Printf("Video created in %s\n", elapsed)
}
