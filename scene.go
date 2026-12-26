package main

import (
	"image"
	"log"
)

const (
	// The assets are pixel art made for this resolution. Scenes are composed
	// at that size and then scaled up; only the text and the photos are drawn at
	// full size.
	sceneWidth  = 256
	sceneHeight = 192
	sceneScale  = 2

	maxLayers  = 10
	labelLayer = maxLayers - 1 // only for the label of the testimonies
)

// Frame is everything that determines how a frame looks, so equal frames are
// drawn the same.
type Frame struct {
	Scene
	Shake image.Point // how far the scene is from its place
	Photo image.Image // covers the scene, which is darker around it
	Page  Page
	Typed int // how many characters of the page are visible

	ElapsedMs float64 // since the dialog started, if its text moves
}

// Scene is a frame without its text and its photo: some images, from back to front. It is an
// array so that scenes can be compared, and may have empty layers.
type Scene [maxLayers]Layer

// Layer is an image with its point (0, 0) at X, Y. The images of some GIFs do
// not start there, because they only have the part that changes.
type Layer struct {
	Image image.Image
	X, Y  int
}

// add puts an image in front of the others.
func (s *Scene) add(img image.Image, x, y int) {
	for i := range labelLayer {
		if s[i].Image == nil {
			s[i] = Layer{Image: img, X: x, Y: y}
			return
		}
	}
	log.Panicf("a scene has more than %d layers", labelLayer)
}
