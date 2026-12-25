package main

import (
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"
)

func TestEveryGifCanBeUsed(t *testing.T) {
	var gifs []string
	for name := range characterConfigs() {
		used := make(map[string]bool)
		character := loadCharacter(name)
		for _, pose := range character.Poses {
			used[pose.TalkGif] = true
			used[pose.IdleGif] = true
		}
		for _, path := range character.Animations {
			used[path] = true
		}
		for _, path := range findFiles(charactersFolder+"/"+name, ".gif") {
			gifs = append(gifs, path)
			if !used[path] {
				t.Errorf("%s is not in any pose nor animation", path)
			}
		}
	}

	if all := findFiles(charactersFolder, ".gif"); len(gifs) != len(all) {
		t.Errorf("the characters have %d GIFs, but there are %d", len(gifs), len(all))
	}
	var wg sync.WaitGroup
	paths := make(chan string)
	for range 8 {
		wg.Go(func() {
			for path := range paths {
				if size := decodeSprites(path).images[0].Bounds(); size.Dx() != sceneWidth || size.Dy() != sceneHeight {
					t.Errorf("%s has the size %v", path, size)
				}
			}
		})
	}
	for _, path := range gifs {
		paths <- path
	}
	close(paths)
	wg.Wait()
}

func TestEveryCharacterIsComplete(t *testing.T) {
	places := findPlaces("aj")
	for name := range characterConfigs() {
		character := loadCharacter(name)
		if character.pose("") == nil || character.Name == "" {
			t.Errorf("%s has no usual pose or no name", name)
		}
		if _, ok := places[character.Location]; !ok {
			t.Errorf("%s is at %q, which does not exist", name, character.Location)
		}
		for poseName, pose := range character.Poses {
			if _, ok := character.Animations[pose.Intro]; pose.Intro != "" && !ok {
				t.Errorf("the pose %s of %s has an unknown intro", poseName, name)
			}
		}
	}
	for gif := range loops {
		name, _, _ := strings.Cut(gif, "-")
		if _, ok := loadCharacter(name).Animations[gif]; !ok {
			t.Errorf("the loop %s does not exist", gif)
		}
	}
}

func TestEveryCueExists(t *testing.T) {
	for animation, cues := range cues {
		name, _, _ := strings.Cut(animation, "-")
		durationMs := loadCharacter(name).animation(animation).durationMs()
		for _, cue := range cues {
			findSound(cue.Sound) // panics if there is none
			if cue.AtMs >= durationMs {
				t.Errorf("%s ends before its %s", animation, cue.Sound)
			}
		}
	}
}

func TestFindPoses(t *testing.T) {
	poses := findPoses("max", map[string]string{
		"max-toss-talk":      "talk",
		"max-toss-talk-loud": "loud",
		"max-toss-idle":      "idle",
		"max-toss-in":        "in",
		"max-zoom-talk":      "zoom",
		"max-damage":         "damage",
	})
	want := map[string]Pose{
		"toss":      {TalkGif: "talk", IdleGif: "idle", Intro: "max-toss-in"},
		"toss-loud": {TalkGif: "loud", IdleGif: "idle", Intro: "max-toss-in"},
		"zoom":      {TalkGif: "zoom", IdleGif: "zoom", StillIdle: true, CloseUp: true},
	}
	if got := slices.Sorted(maps.Keys(poses)); !slices.Equal(got, slices.Sorted(maps.Keys(want))) {
		t.Fatalf("got the poses %q", got)
	}
	for name, pose := range want {
		if *poses[name] != pose {
			t.Errorf("%s: got %+v, want %+v", name, *poses[name], pose)
		}
	}
}
