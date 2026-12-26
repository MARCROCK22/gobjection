package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
)

// Save renders the video to outputPath. The frames are piped to FFmpeg as they
// are drawn, so drawing and encoding happen at the same time.
func (v *Video) Save(outputPath string) error {
	if len(v.frames) == 0 {
		return errors.New("there is nothing to show: the script is empty or has no visible text")
	}

	args := []string{
		"-v", "error",
		"-y",
		"-f", "rawvideo",
		"-pixel_format", "rgba",
		"-video_size", fmt.Sprintf("%dx%d", videoWidth, videoHeight),
		"-framerate", strconv.Itoa(fps),
		"-i", "pipe:0",
	}

	if len(v.audios) > 0 {
		trackPath, err := v.writeAudioTrack()
		if err != nil {
			return fmt.Errorf("write audio track: %w", err)
		}
		defer os.Remove(trackPath)

		args = append(args,
			"-f", "f32le",
			"-ar", strconv.Itoa(sampleRate),
			"-ac", strconv.Itoa(audioChannels),
			"-i", trackPath,
			"-c:a", "aac",
			// Lowers only what would be too loud when several sounds overlap.
			"-af", "alimiter=limit=1:level=false:latency=true",
		)
	}

	args = append(args,
		"-c:v", "libx264",
		"-pix_fmt", "yuv420p",
		outputPath,
	)

	painter := NewPainter()
	ffmpeg := exec.Command("ffmpeg", args...)
	ffmpeg.Stdout = os.Stdout
	ffmpeg.Stderr = os.Stderr
	stdin, err := ffmpeg.StdinPipe()
	if err != nil {
		return fmt.Errorf("open ffmpeg input: %w", err)
	}
	if err := ffmpeg.Start(); err != nil {
		return fmt.Errorf("start ffmpeg: %w", err)
	}

	// Closing stdin tells FFmpeg that there are no more frames.
	writeErr := errors.Join(painter.WriteFrames(stdin, v.frames), stdin.Close())
	// If FFmpeg fails, its own error explains more than the broken pipe.
	if err := ffmpeg.Wait(); err != nil {
		return fmt.Errorf("run ffmpeg: %w", err)
	}
	if writeErr != nil {
		return fmt.Errorf("send frames to ffmpeg: %w", writeErr)
	}
	return nil
}

// writeAudioTrack mixes the audios into a temporary file of raw samples.
func (v *Video) writeAudioTrack() (path string, err error) {
	sounds, err := decodeSounds(v.audios)
	if err != nil {
		return "", err
	}
	track := mixAudios(v.audios, sounds)

	file, err := os.CreateTemp("", "gobjection-*.f32le")
	if err != nil {
		return "", err
	}
	err = errors.Join(writeSamples(file, track), file.Close())
	if err != nil {
		os.Remove(file.Name())
		return "", err
	}
	return file.Name(), nil
}
