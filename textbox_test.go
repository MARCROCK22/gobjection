package main

import (
	"image"
	"strings"
	"testing"
)

// drawnIn returns the pixels of an image that are not transparent.
func drawnIn(img image.Image) image.Rectangle {
	var drawn image.Rectangle
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if _, _, _, alpha := img.At(x, y).RGBA(); alpha > 0 {
				drawn = drawn.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return drawn
}

func TestArrowSlides(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		var places []image.Rectangle
		for elapsedMs := 0.0; elapsedMs < 300; elapsedMs += 10 {
			var scene Scene
			scene.addArrow(rtl, elapsedMs)
			places = append(places, drawnIn(composeScene(scene)))
		}

		moves := false
		for _, place := range places {
			if place.Min.Y != places[0].Min.Y || place.Size() != places[0].Size() {
				t.Errorf("rtl %t: the arrow is at %v and at %v", rtl, places[0], place)
			}
			if textEnd := videoWidth - textX; !rtl && place.Min.X < textEnd {
				t.Errorf("the arrow is at %v, over the text", place)
			}
			moves = moves || place.Min.X != places[0].Min.X
		}
		if !moves {
			t.Errorf("rtl %t: the arrow does not move", rtl)
		}
	}
}

func TestNametag(t *testing.T) {
	short, long := loadNametag("Maya"), loadNametag(strings.Repeat("Maya ", 1_000))
	if short.X != 1 || short.Image.Bounds().Dy() != nametagHeight {
		t.Errorf("a name is at %d with the size %v", short.X, short.Image.Bounds())
	}
	if width := long.Image.Bounds().Dx(); width > maxNameWidth+2*nametagPadding || width < maxNameWidth/2 {
		t.Errorf("a long name has %d pixels", width)
	}
	arabic := loadNametag("مايا")
	if end := arabic.X + arabic.Image.Bounds().Dx(); end != sceneWidth-1 {
		t.Errorf("an Arabic name ends at %d, want on the right", end)
	}
	for _, name := range []string{"सीता", "ผู้ใหญ่", "ស្រីពេជ្រ", "မြင့်"} {
		tag := loadNametag(name)
		if tag.Y >= nametagY {
			t.Errorf("the box of %s doesn't grow upwards", name)
		}
		if last := tag.Y + tag.Image.Bounds().Dy(); last < nametagY+nametagHeight {
			t.Errorf("the box of %s ends at %d, so it doesn't touch the textbox", name, last)
		}
	}
}
