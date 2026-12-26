package main

import (
	"image"
	"image/gif"
	"io/fs"
	"log"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/fogleman/gg"
	_ "golang.org/x/image/webp" // for the evidence
)

var (
	loadImage   = memoize(decodeImage)
	loadSprites = memoize(decodeSprites)
)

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

// findFiles returns the paths of the files inside a folder that have one of the
// extensions. Their names include the subfolder, but not the extension.
func findFiles(folder string, extensions ...string) map[string]string {
	folder = filepath.ToSlash(folder)
	files := make(map[string]string)
	err := filepath.WalkDir(folder, func(file string, entry fs.DirEntry, err error) error {
		extension := path.Ext(file)
		if err != nil || !slices.Contains(extensions, extension) {
			return err
		}
		file = filepath.ToSlash(file)
		name := strings.TrimPrefix(strings.TrimSuffix(file, extension), folder+"/")
		files[name] = file
		return nil
	})
	if err != nil {
		log.Panicf("failed to list folder %s: %v", folder, err)
	}
	return files
}

// choose returns the option with that name. What the options are is only used
// to explain that there is none.
func choose[T any](what string, options map[string]T, name string) T {
	option, ok := options[name]
	if !ok {
		names := slices.Sorted(maps.Keys(options))
		log.Panicf("unknown %s: %q. It can be: %s", what, name, strings.Join(names, ", "))
	}
	return option
}

func decodeImage(path string) image.Image {
	img, err := gg.LoadImage(path)
	if err != nil {
		log.Panicf("failed to load image from path %s: %v", path, err)
	}
	return img
}

// Sprites are the images of a GIF along with when each one stops being shown.
type Sprites struct {
	images []image.Image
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

	sprites := &Sprites{}
	endMs := 0
	for i, delay := range decoded.Delay {
		endMs += delay * 10 // GIF delays are in hundredths of a second
		sprites.images = append(sprites.images, decoded.Image[i])
		sprites.endsMs = append(sprites.endsMs, endMs)
	}
	if endMs == 0 {
		log.Panicf("gif from path %s has no duration", path)
	}
	return sprites
}

// still returns only the first sprite.
func (s *Sprites) still() *Sprites {
	return &Sprites{images: s.images[:1], endsMs: []int{1}}
}

func (s *Sprites) durationMs() int {
	return s.endsMs[len(s.endsMs)-1]
}

// at returns the sprite visible at elapsedMs, or false once the GIF is over.
func (s *Sprites) at(elapsedMs float64) (image.Image, bool) {
	for i, endMs := range s.endsMs {
		if int(elapsedMs) < endMs {
			return s.images[i], true
		}
	}
	return nil, false
}

// loopAt returns the sprite visible at elapsedMs, repeating the GIF forever.
// Unlike in at, each sprite is still visible at the exact moment it ends.
func (s *Sprites) loopAt(elapsedMs float64) image.Image {
	loopMs := int(elapsedMs) % s.durationMs()
	for i, endMs := range s.endsMs {
		if loopMs <= endMs {
			return s.images[i]
		}
	}
	return s.images[len(s.images)-1]
}
