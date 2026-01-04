package main

type VideoOptions struct {
	Data []Data `json:"data"`
}

type Data struct {
	// dialog
	Kind          string `json:"kind"`
	Name          string `json:"name"`
	Content       string `json:"content"`
	CharacterName string `json:"character_name"`
	AnimationName string `json:"animation_name"`
}

type DrawFrame struct {
	ChunkedParsedChar [][]ParsedChar
	framesNeeded      int
	Data              Data
}
