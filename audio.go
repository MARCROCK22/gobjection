package main

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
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

// span returns which samples of the track an audio takes, given its sound.
func (a AudioInput) span(sound []float32) (start, length int) {
	start = samplesIn(time.Duration(a.OffsetMs) * time.Millisecond)
	if a.Duration > 0 {
		return start, samplesIn(a.Duration)
	}
	return start, len(sound)
}

// mixAudios adds up all the sounds in a single track of interleaved samples.
func mixAudios(audios []AudioInput) ([]float32, error) {
	sounds, err := decodeSounds(audios)
	if err != nil {
		return nil, err
	}

	// The track is too big to have copies of it while it grows.
	total := 0
	for _, audio := range audios {
		start, length := audio.span(sounds[audio.Path])
		total = max(total, start+length)
	}
	track := make([]float32, total)
	for _, audio := range audios {
		sound := sounds[audio.Path]
		start, length := audio.span(sound)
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
	output, err := ffmpeg.StdoutPipe()
	if err == nil {
		err = ffmpeg.Start()
	}
	if err != nil {
		return nil, fmt.Errorf("decode sound %s: %w", path, err)
	}

	sound, readErr := readSamples(output)
	if err := errors.Join(readErr, ffmpeg.Wait()); err != nil {
		return nil, fmt.Errorf("decode sound %s: %w", path, err)
	}
	if len(sound) == 0 {
		return nil, fmt.Errorf("decode sound %s: it is empty", path)
	}
	return sound, nil
}

const (
	sampleSize  = 4 // bytes
	samplesOnce = 16 << 10
)

// readSamples reads all the samples of r without having all its bytes in memory
// as well.
func readSamples(r io.Reader) ([]float32, error) {
	reader := bufio.NewReaderSize(r, samplesOnce*sampleSize)
	var samples []float32
	var sample [sampleSize]byte
	for {
		_, err := io.ReadFull(reader, sample[:])
		if err == io.EOF {
			return samples, nil
		}
		if err != nil {
			return nil, err
		}
		samples = append(samples, math.Float32frombits(binary.LittleEndian.Uint32(sample[:])))
	}
}

// writeSamples writes what readSamples reads, a few at a time for the same
// reason.
func writeSamples(w io.Writer, samples []float32) error {
	buffer := make([]byte, 0, samplesOnce*sampleSize)
	for some := range slices.Chunk(samples, samplesOnce) {
		buffer = buffer[:0]
		for _, sample := range some {
			buffer = binary.LittleEndian.AppendUint32(buffer, math.Float32bits(sample))
		}
		if _, err := w.Write(buffer); err != nil {
			return err
		}
	}
	return nil
}
