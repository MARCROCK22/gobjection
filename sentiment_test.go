package main

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestEveryMoodHasPoses(t *testing.T) {
	for name, config := range ownCharacters() {
		character := loadCharacter(config)
		for sentiment, poses := range character.moods {
			for _, pose := range poses {
				if character.Poses[pose] == nil {
					t.Errorf("%s has no pose %q, which is for the sentiment %d", name, pose, sentiment)
				}
			}
		}
	}
}

// guessForTests is used instead of the model. It is less sure of what starts with "maybe".
func guessForTests(text string) Guess {
	text, unsure := strings.CutPrefix(text, "maybe ")
	guess := Guess{Sentiment: Neutral, Confidence: 0.9}
	if unsure {
		guess.Confidence = 0.4
	}
	switch {
	case strings.HasPrefix(text, "good"):
		guess.Sentiment = Positive
	case strings.HasPrefix(text, "bad"):
		guess.Sentiment = Negative
	}
	return guess
}

func TestAutoPose(t *testing.T) {
	video := NewVideo(VideoOptions{})
	video.autoPose = true
	video.guessOf = guessForTests
	poseOf := func(data Data) string {
		data.Kind = "dialog"
		video.add(data)
		for name, pose := range video.character(data.CharacterName).Poses {
			if video.camera.shot.Pose == pose {
				return name
			}
		}
		t.Fatalf("%+v is in an unknown pose", data)
		return ""
	}

	phoenix := video.character("phoenix")
	for prefix, sentiment := range map[string]Sentiment{"good": Positive, "bad": Negative, "so": Neutral} {
		seen := make(map[string]bool)
		for i := range 40 {
			text := prefix + strings.Repeat("!", i)
			pose := poseOf(Data{CharacterName: "phoenix", Content: text})
			if again := poseOf(Data{CharacterName: "phoenix", Content: text}); again != pose {
				t.Errorf("%q is said as %s and then as %s", text, pose, again)
			}
			seen[pose] = true
		}
		if got, want := slices.Sorted(maps.Keys(seen)), slices.Sorted(slices.Values(phoenix.moods[sentiment])); !slices.Equal(got, want) {
			t.Errorf("the texts that start with %q are said as %v, want %v", prefix, got, want)
		}
	}

	if pose := poseOf(Data{CharacterName: "phoenix", Content: "good", Pose: "sweating"}); pose != "sweating" {
		t.Errorf("the pose of the script was changed to %s", pose)
	}
	if pose := poseOf(Data{CharacterName: "phoenix", Content: "**good**"}); !slices.Contains(phoenix.moods[Positive], pose) {
		t.Errorf("a happy text in bold is said as %s", pose)
	}
	if pose := poseOf(Data{CharacterName: "godot", Content: "good"}); pose != "normal" {
		t.Errorf("a character without happy poses is %s", pose)
	}
	video.autoPose = false
	if pose := poseOf(Data{CharacterName: "phoenix", Content: "bad"}); pose != "normal" {
		t.Errorf("without auto_pose, the pose is %s", pose)
	}
}

func TestSentimentModel(t *testing.T) {
	if !exists(tokenizerPath) || !exists(networkPath) || !exists(libraryPath()) {
		t.Skip("the model is not downloaded")
	}
	model, err := loadSentimentModel()
	if err != nil {
		t.Fatal(err)
	}

	// What the original tokenizer returns.
	want := []int64{0, 47958, 4, 3936, 17555, 2776, 32, 2}
	if got := model.tokenizer.encode("Hola, ¿qué tal?"); !slices.Equal(got, want) {
		t.Errorf("got the tokens %v, want %v", got, want)
	}

	for text, want := range map[string]Sentiment{
		"me encanta, eres el mejor":       Positive,
		"esto es una mierda, no funciona": Negative,
		"nos vemos mañana a las cinco":    Neutral,
		"I hate this so much":             Negative,
		"今日はとても楽しかったです":                   Positive,
		"Я тебя люблю":                    Positive,
		strings.Repeat("te odio ", 1_000): Negative,
	} {
		if got := model.guessOf(text).Sentiment; got != want {
			t.Errorf("the sentiment of %.40q is %d, want %d", text, got, want)
		}
	}
	if got := model.guessOf("te odio, eres lo peor").Confidence; got < 0.8 || got > 1 {
		t.Errorf("it is sure of a very negative text only with %.2f", got)
	}
	model.guessOf("") // it must not fail
}

func TestWrongNetwork(t *testing.T) {
	if !exists(libraryPath()) {
		t.Skip("the model is not downloaded")
	}
	if _, err := loadONNX(t.TempDir() + "/missing"); err == nil {
		t.Error("a missing library was loaded")
	}
	model := sentimentModel()
	if _, err := newNetwork(model.network.api, []byte("this is not a network")); err == nil {
		t.Error("a wrong network was loaded")
	}
	if err := model.network.run(map[string][]int64{"wrong": {1}}, "logits", make([]float32, sentimentCount)); err == nil {
		t.Error("a wrong input was accepted")
	}
}
