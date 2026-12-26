package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestSamples(t *testing.T) {
	for _, count := range []int{0, 1, samplesOnce, samplesOnce*2 + 3} {
		samples := make([]float32, count)
		for i := range samples {
			samples[i] = float32(i)/3 - 100
		}
		var written, want bytes.Buffer
		if err := writeSamples(&written, samples); err != nil {
			t.Fatal(err)
		}
		if err := binary.Write(&want, binary.LittleEndian, samples); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(written.Bytes(), want.Bytes()) {
			t.Errorf("%d samples are not written as little-endian floats", count)
		}
		if read, err := readSamples(&written); err != nil || !slices.Equal(read, samples) {
			t.Errorf("got %d samples and the error %v after writing %d", len(read), err, count)
		}
	}

	if _, err := readSamples(strings.NewReader("12345")); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("got the error %v with half a sample", err)
	}
}

func TestMixAudios(t *testing.T) {
	const (
		path     = "beep"
		offsetMs = 100
	)
	sound := make([]float32, samplesIn(time.Second/2))
	for i := range sound {
		sound[i] = float32(i%1_000) / 1_000
	}
	sounds := map[string][]float32{path: sound}
	offset := samplesIn(offsetMs * time.Millisecond)

	track := mixAudios([]AudioInput{
		{Path: path, OffsetMs: offsetMs, Volume: 0.5},
		{Path: path, Volume: 1}, // it starts before, and they overlap
	}, sounds)
	if want := offset + len(sound); len(track) != want {
		t.Fatalf("the track has %d samples, want %d", len(track), want)
	}
	for i, got := range track {
		var want float32
		if i >= offset {
			want += sound[i-offset] * 0.5
		}
		if i < len(sound) {
			want += sound[i]
		}
		if got != want {
			t.Fatalf("the sample %d is %v, want %v", i, got, want)
		}
	}

	duration := 3 * time.Second // longer than the sound, so it is repeated
	track = mixAudios([]AudioInput{{Path: path, OffsetMs: offsetMs, Duration: duration, Volume: 1}}, sounds)
	if want := offset + samplesIn(duration); len(track) != want {
		t.Fatalf("the repeated sound ends in the sample %d, want %d", len(track), want)
	}
	if again := offset + len(sound); !slices.Equal(track[again:again+len(sound)], sound) {
		t.Error("the sound is not repeated")
	}
	if last := track[len(track)-1]; last > 0.01 {
		t.Errorf("the repeated sound ends at %v instead of fading out", last)
	}
}
