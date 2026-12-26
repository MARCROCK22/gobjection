package main

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/fogleman/gg"
	"golang.org/x/image/draw"
	"golang.org/x/image/math/fixed"
)

const (
	sheetColumns  = 4
	labelHeight   = 40
	labelBaseline = 28
)

// Picture shows what a pose or an animation looks like.
type Picture struct {
	Name  string
	Scene Scene
}

// showCharacter lists the poses and the animations of a character, and draws
// them in an image that it creates in the current folder.
func showCharacter(nameOrFolder string) error {
	current, err := os.Getwd()
	if err != nil {
		return err
	}
	if _, err := enterProgramFolder(); err != nil {
		return err
	}
	config := findCharacter(nameOrFolder, current)
	character := loadCharacter(config)

	poses, animations := character.names()
	fmt.Println("Usual pose:", character.defaultPose)
	fmt.Println("Poses:", strings.Join(poses, ", "))
	if len(animations) > 0 {
		fmt.Println("Animations:", strings.Join(animations, ", "))
	}

	// It is not only the name of the character, because there may be an image
	// for the evidence with it.
	imageName := path.Base(path.Dir(config)) + "-poses.png"
	if err := gg.SavePNG(filepath.Join(current, imageName), drawSheet(character.pictures())); err != nil {
		return err
	}
	log.Printf("They are drawn in %s", imageName)
	return nil
}

// findCharacter returns the path of the config of a character. It can be one of
// the program, one of the scripts in the current folder, or any other if its
// folder is given.
func findCharacter(nameOrFolder, current string) string {
	folder := nameOrFolder
	if !filepath.IsAbs(folder) {
		folder = filepath.Join(current, folder)
	}
	config := filepath.ToSlash(filepath.Join(folder, "config.toml"))
	if exists(config) || strings.ContainsAny(nameOrFolder, `/\`) {
		return config
	}
	characters := findCharacters(charactersFolder, customCharactersFolder, filepath.Join(current, "characters"))
	return choose("character", characters, nameOrFolder)
}

// names returns the ones of the poses and the ones of the animations.
func (c *Character) names() (poses, animations []string) {
	return slices.Sorted(maps.Keys(c.Poses)), slices.Sorted(maps.Keys(c.Animations))
}

// pictures returns the ones of the poses and the ones of the animations.
func (c *Character) pictures() (poses, animations []Picture) {
	video := &Video{places: findPlaces("aj"), camera: NewCamera()}
	picture := func(name string, closeUp bool, sprite image.Image) Picture {
		return Picture{Name: name, Scene: video.shoot(Shot{Location: c.Location, CloseUp: closeUp}, sprite, 0)}
	}
	poseNames, animationNames := c.names()
	for _, name := range poseNames {
		pose := c.Poses[name]
		poses = append(poses, picture(name, pose.CloseUp, pose.idle().images[0]))
	}
	for _, name := range animationNames {
		sprites := c.animation(name)
		// They often start and end like the usual pose.
		middle := sprites.loopAt(float64(sprites.durationMs()) / 2)
		animations = append(animations, picture(name, isCloseUp(name), middle))
	}
	return poses, animations
}

// drawSheet draws some pictures with their names below. The animations start in
// a new row.
func drawSheet(poses, animations []Picture) *image.RGBA {
	rows := slices.Concat(
		slices.Collect(slices.Chunk(poses, sheetColumns)),
		slices.Collect(slices.Chunk(animations, sheetColumns)),
	)
	columns := min(max(len(poses), len(animations)), sheetColumns)
	sheet := image.NewRGBA(image.Rect(0, 0, columns*videoWidth, len(rows)*(videoHeight+labelHeight)))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(color.Black), image.Point{}, draw.Src)
	for i, row := range rows {
		for j, picture := range row {
			corner := image.Pt(j*videoWidth, i*(videoHeight+labelHeight))
			scene := composeScene(picture.Scene)
			draw.Draw(sheet, scene.Bounds().Add(corner), scene, image.Point{}, draw.Src)
			drawLabel(sheet, corner.Add(image.Pt(videoWidth/2, videoHeight+labelBaseline)), picture.Name)
		}
	}
	return sheet
}

// drawLabel draws a line of text with the center of its baseline at a point.
func drawLabel(dst draw.Image, center image.Point, text string) {
	font := textFont()
	glyphs, width := font.layout(text, false)
	origin := fixed.P(center.X-width.Round()/2, center.Y)
	for _, glyph := range glyphs {
		font.draw(dst, origin, glyph, 0)
	}
}
