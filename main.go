package main

func main() {
	video := NewVideo(VideoOptions{
		[]Data{
			{
				Kind:          "dialog",
				Name:          "psvm",
				Content:       "el diablo loco",
				CharacterName: "klavier",
			},
		},
	})

	video.Draw()
	video.Save("output.mp4")
}
