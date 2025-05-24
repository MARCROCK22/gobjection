package manipulate

import (
	"image"
	"runtime"
	"sync"
)

func ScaleToSize(src image.Image, width, height int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	srcBounds := src.Bounds()
	dx := srcBounds.Dx()
	dy := srcBounds.Dy()

	numWorkers := min(height, runtime.NumCPU())

	var wg sync.WaitGroup
	linesPerWorker := height / numWorkers

	for i := range numWorkers {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			startY := workerID * linesPerWorker
			endY := startY + linesPerWorker
			if workerID == numWorkers-1 {
				endY = height
			}

			for y := startY; y < endY; y++ {
				for x := range width {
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
