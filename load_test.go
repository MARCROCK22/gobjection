package main

import (
	"image"
	"image/color"
	"image/gif"
	"os"
	"path/filepath"
	"testing"
)

// Many programs only save what changes from one image of a GIF to the next.
func TestGifWithPartialImages(t *testing.T) {
	palette := color.Palette{color.Transparent, color.White, color.Black}
	const none, white, black = 0, 1, 2
	fill := func(x0, x1 int, index uint8) *image.Paletted {
		img := image.NewPaletted(image.Rect(x0, 0, x1, 1), palette)
		for i := range img.Pix {
			img.Pix[i] = index
		}
		return img
	}
	encoded := &gif.GIF{
		Config: image.Config{ColorModel: palette, Width: 4, Height: 1},
		Image: []*image.Paletted{
			fill(0, 4, white),
			fill(1, 2, black), // over the first one
			fill(2, 3, black), // over the other two, and then it is undone
			fill(3, 4, black), // over the first two, and then it leaves a hole
			fill(0, 1, none),  // changes nothing
		},
		Delay:    []int{10, 10, 10, 10, 10},
		Disposal: []byte{gif.DisposalNone, 0, gif.DisposalPrevious, gif.DisposalBackground, gif.DisposalNone},
	}
	path := filepath.Join(t.TempDir(), "partial.gif")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := gif.EncodeAll(file, encoded); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	for i, want := range []string{"WWWW", "WBWW", "WBBW", "WBWB", "WBW."} {
		got := ""
		img := decodeSprites(path).images[i]
		for x := range 4 {
			letters := map[color.Color]string{
				color.RGBA{}:                       ".",
				color.RGBA{0xff, 0xff, 0xff, 0xff}: "W",
				color.RGBA{0, 0, 0, 0xff}:          "B",
			}
			got += letters[color.RGBAModel.Convert(img.At(x, 0))]
		}
		if got != want {
			t.Errorf("the image %d is %q, want %q", i, got, want)
		}
	}
}
