package main

import (
	"errors"
	"log"
	"os/exec"
	"time"
)

func main() {
	start := time.Now()
	video := NewVideo(VideoOptions{
		Data: []Data{
			{
				Kind:          "animation",
				Name:          "psvm",
				CharacterName: "phoenix",
				AnimationName: "phoenix-deskslam",
			}, {
				Kind:          "dialog",
				CharacterName: "phoenix",
				Content:       "pero somo loco",
			},
		},
	})

	err := video.Save("output.mp4")
	if errors.Is(err, exec.ErrNotFound) {
		log.Fatal("Error: Asegúrate de tener FFmpeg instalado y en el PATH.")
	}
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	log.Printf("¡Éxito! Video renderizado en %s", time.Since(start))
}
