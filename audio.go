package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"time"
)

const (
	sampleRate    = 44_100
	audioChannels = 2
)

// fadeOut is how long repeated sounds take to end.
const fadeOut = 300 * time.Millisecond

// AudioInput is a sound that starts playing at OffsetMs. If Duration is set,
// the sound is repeated or cut to last exactly that long.
type AudioInput struct {
	Path     string
	OffsetMs int
	Duration time.Duration
	Volume   float32 // 1 leaves the sound as it is
}

// mixAudios adds up all the sounds in a single track of interleaved samples.
func mixAudios(audios []AudioInput) ([]float32, error) {
	sounds, err := decodeSounds(audios)
	if err != nil {
		return nil, err
	}

	var track []float32
	for _, audio := range audios {
		sound := sounds[audio.Path]
		length := len(sound)
		if audio.Duration > 0 {
			length = samplesIn(audio.Duration)
		}

		start := samplesIn(time.Duration(audio.OffsetMs) * time.Millisecond)
		if missing := start + length - len(track); missing > 0 {
			track = append(track, make([]float32, missing)...)
		}
		for i := range length {
			volume := audio.Volume
			if audio.Duration > 0 {
				volume *= min(1, float32(length-i)/float32(samplesIn(fadeOut)))
			}
			track[start+i] += sound[i%len(sound)] * volume
		}
	}
	return track, nil
}

// samplesIn returns how many samples, counting all the channels, last for d.
func samplesIn(d time.Duration) int {
	return int(d*sampleRate/time.Second) * audioChannels
}

// decodeSounds decodes each distinct sound once, in parallel.
func decodeSounds(audios []AudioInput) (map[string][]float32, error) {
	var paths []string
	for _, audio := range audios {
		if !slices.Contains(paths, audio.Path) {
			paths = append(paths, audio.Path)
		}
	}

	decoded := make([][]float32, len(paths))
	errs := make([]error, len(paths))
	var wg sync.WaitGroup
	turns := make(chan struct{}, runtime.NumCPU())
	for i, path := range paths {
		wg.Go(func() {
			turns <- struct{}{}
			decoded[i], errs[i] = decodeSound(path)
			<-turns
		})
	}
	wg.Wait()

	sounds := make(map[string][]float32)
	for i, path := range paths {
		sounds[path] = decoded[i]
	}
	return sounds, errors.Join(errs...)
}

func decodeSound(path string) ([]float32, error) {
	ffmpeg := exec.Command("ffmpeg",
		"-v", "error",
		"-i", path,
		"-f", "f32le",
		"-ar", strconv.Itoa(sampleRate),
		// Plays mono sounds at full volume on both sides ("-ac 2" would lower
		// them by 3 dB) and leaves stereo ones as they are.
		"-af", "pan=stereo|FL=FL+FC|FR=FR+FC",
		"pipe:1",
	)
	ffmpeg.Stderr = os.Stderr
	pcm, err := ffmpeg.Output()
	if err != nil {
		return nil, fmt.Errorf("decode sound %s: %w", path, err)
	}

	sound := make([]float32, len(pcm)/4)
	if _, err := binary.Decode(pcm, binary.LittleEndian, sound); err != nil {
		return nil, fmt.Errorf("decode sound %s: %w", path, err)
	}
	if len(sound) == 0 {
		return nil, fmt.Errorf("decode sound %s: it is empty", path)
	}
	return sound, nil
}
