package main

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/image/draw"
)

func TestFindCharacter(t *testing.T) {
	current := t.TempDir()
	config := filepath.ToSlash(filepath.Join(current, "characters", "gopher", "config.toml"))
	if err := os.MkdirAll(filepath.Dir(config), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	tests := []struct{ name, character, current, want string }{
		{"of the games", "phoenix", current, ownCharacters()["phoenix"]},
		{"custom", "claude", current, ownCharacters()["claude"]},
		{"of the scripts in the folder", "gopher", current, config},
		{"relative folder", "characters/gopher", current, config},
		{"relative folder without slashes", "gopher", filepath.Join(current, "characters"), config},
		{"absolute folder", filepath.Dir(config), t.TempDir(), config},
		{"the current folder", ".", filepath.Dir(config), config},
		{"missing folder", "./phoenix", current, filepath.ToSlash(filepath.Join(current, "phoenix", "config.toml"))},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := findCharacter(test.character, test.current); got != test.want {
				t.Errorf("got %s, want %s", got, test.want)
			}
		})
	}

	defer func() {
		if message, _ := recover().(string); !strings.Contains(message, "gopher") || !strings.Contains(message, "phoenix") {
			t.Errorf("got %q, want the characters that there are", message)
		}
	}()
	findCharacter("?", current)
}

func TestEveryNameFitsBelowItsPicture(t *testing.T) {
	for character, config := range ownCharacters() {
		poses, animations := loadCharacter(config).names()
		for _, name := range slices.Concat(poses, animations) {
			if _, width := textFont().layout(name, false); width.Ceil() > videoWidth {
				t.Errorf("the name of %s of %s is wider than its picture", name, character)
			}
		}
	}
}

func TestDrawSheet(t *testing.T) {
	red, blue := color.RGBA{R: 255, A: 255}, color.RGBA{B: 255, A: 255}
	pictures := func(count int, color color.Color) []Picture {
		var scene Scene
		img := image.NewRGBA(image.Rect(0, 0, sceneWidth, sceneHeight))
		draw.Draw(img, img.Bounds(), image.NewUniform(color), image.Point{}, draw.Src)
		scene.add(img, 0, 0)
		return slices.Repeat([]Picture{{Name: "name", Scene: scene}}, count)
	}

	tests := []struct {
		name              string
		poses, animations int
		columns, rows     int
	}{
		{"no animations", 2, 0, 2, 1},
		{"more animations than poses", 1, 3, 3, 2},
		{"full rows", 4, 4, 4, 2},
		{"several rows", 5, 9, 4, 5},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			sheet := drawSheet(pictures(test.poses, red), pictures(test.animations, blue))
			const rowHeight = videoHeight + labelHeight
			if want := image.Rect(0, 0, test.columns*videoWidth, test.rows*rowHeight); sheet.Bounds() != want {
				t.Fatalf("got the size %v, want %v", sheet.Bounds(), want)
			}

			drawn := make(map[color.RGBA]int)
			for row := range test.rows {
				kinds := make(map[color.RGBA]bool)
				for column := range test.columns {
					center := sheet.RGBAAt(column*videoWidth+videoWidth/2, row*rowHeight+videoHeight/2)
					drawn[center]++
					kinds[center] = true
				}
				if kinds[red] && kinds[blue] {
					t.Errorf("the row %d has poses and animations", row)
				}
			}
			if drawn[red] != test.poses || drawn[blue] != test.animations {
				t.Errorf("got %d poses and %d animations, want %d and %d", drawn[red], drawn[blue], test.poses, test.animations)
			}
		})
	}
}

func TestPictures(t *testing.T) {
	character := loadCharacter(ownCharacters()["phoenix"])
	poses, animations := character.pictures()
	if len(poses) != len(character.Poses) || len(animations) != len(character.Animations) {
		t.Errorf("got %d poses and %d animations, want %d and %d",
			len(poses), len(animations), len(character.Poses), len(character.Animations))
	}
}
