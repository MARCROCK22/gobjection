package main

import (
	"image"
	"image/gif"
	"log"
	"os"

	"github.com/fogleman/gg"
	"golang.org/x/image/font"
)

var loadSprites = memoize(decodeSprites)

// memoize caches the result of load for each name. It is not safe for
// concurrent use.
func memoize[T any](load func(name string) T) func(name string) T {
	cache := make(map[string]T)
	return func(name string) T {
		if asset, ok := cache[name]; ok {
			return asset
		}
		asset := load(name)
		cache[name] = asset
		return asset
	}
}

func decodeImage(path string) image.Image {
	img, err := gg.LoadImage(path)
	if err != nil {
		log.Panicf("failed to load image from path %s: %v", path, err)
	}
	return img
}

func loadFontFace(path string, size float64) font.Face {
	face, err := gg.LoadFontFace(path, size)
	if err != nil {
		log.Panicf("failed to load font face from path %s: %v", path, err)
	}
	return face
}

// Sprites are the images of a GIF along with when each one stops being shown.
type Sprites struct {
	images []*image.Paletted
	endsMs []int
}

func decodeSprites(path string) *Sprites {
	file, err := os.Open(path)
	if err != nil {
		log.Panicf("failed to open gif from path %s: %v", path, err)
	}
	defer file.Close()

	decoded, err := gif.DecodeAll(file)
	if err != nil {
		log.Panicf("failed to decode gif from path %s: %v", path, err)
	}

	sprites := &Sprites{images: decoded.Image}
	endMs := 0
	for _, delay := range decoded.Delay {
		endMs += delay * 10 // GIF delays are in hundredths of a second
		sprites.endsMs = append(sprites.endsMs, endMs)
	}
	if endMs == 0 {
		log.Panicf("gif from path %s has no duration", path)
	}
	return sprites
}

// at returns the sprite visible at elapsedMs, or false once the GIF is over.
func (s *Sprites) at(elapsedMs float64) (*image.Paletted, bool) {
	for i, endMs := range s.endsMs {
		if int(elapsedMs) < endMs {
			return s.images[i], true
		}
	}
	return nil, false
}

// loopAt returns the sprite visible at elapsedMs, repeating the GIF forever.
// Unlike in at, each sprite is still visible at the exact moment it ends.
func (s *Sprites) loopAt(elapsedMs float64) *image.Paletted {
	last := len(s.endsMs) - 1
	loopMs := int(elapsedMs) % s.endsMs[last]
	for i, endMs := range s.endsMs {
		if loopMs <= endMs {
			return s.images[i]
		}
	}
	return s.images[last]
}
