package main

import "os"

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
				Content:       "hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa hola pues pe causa ",
				CharacterName: "phoenix",
			},
		},
	})

	video.PreCalculate()
	video.Draw()
	video.Save("output.mp4")
}
