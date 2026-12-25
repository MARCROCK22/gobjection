package main

// VideoOptions describes the script of a video: what happens, in order.
type VideoOptions struct {
	Data []Data `json:"data"`
}

// Data is one entry of the script. Kind decides which other fields are used:
//   - "dialog": CharacterName says Content.
//   - "animation": CharacterName performs AnimationName.
type Data struct {
	Kind          string `json:"kind"`
	Name          string `json:"name"`
	Content       string `json:"content"`
	CharacterName string `json:"character_name"`
	AnimationName string `json:"animation_name"`
}
