package main

import (
	"log"
	"os"
	"time"
)

func main() {
	files, err := os.ReadDir("frames")
	if err != nil {
		panic(err)
	}

	for _, file := range files {
		// if file.Name() == "frame-0.png" || file.Name() == "frame-test.png" {
		// 	continue
		// }
		err := os.Remove("frames/" + file.Name())
		if err != nil {
			panic(err)
		}
	}

	video := NewVideo(VideoOptions{
		[]Data{
			{
				Kind:          "dialog",
				Name:          "psvm",
				Content:       "hola pues pe cahola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa ",
				CharacterName: "klavier",
			},
			{
				Kind:          "animation",
				Name:          "psvm",
				Content:       "hola pues pe cahola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa ",
				CharacterName: "klavier",
				AnimationName: "klavier-guitar",
			}, {
				Kind:          "animation",
				Name:          "psvm",
				Content:       "hola pues pe cahola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa ",
				CharacterName: "klavier",
				AnimationName: "klavier-guitar",
			}, {
				Kind:          "dialog",
				Name:          "psvm",
				Content:       "hola pues pe cahola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa ",
				CharacterName: "klavier",
			},
		},
	})

	start := time.Now()
	video.PreCalculate()
	elapsed := time.Since(start)
	log.Printf("pre-calculation done in %s", elapsed)
	start = time.Now()
	video.Draw()
	elapsed = time.Since(start)
	log.Printf("drawing done in %s", elapsed)
	start = time.Now()
	video.Save("output.mp4")
	elapsed = time.Since(start)
	log.Printf("video saved in %s", elapsed)
}
