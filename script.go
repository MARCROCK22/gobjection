package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// readScript reads the options of a video from a JSON file. The paths of the
// evidence are relative to its folder, which may have characters as well.
func readScript(path string) (VideoOptions, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return VideoOptions{}, err
	}
	text = bytes.TrimPrefix(text, []byte("\ufeff")) // some editors add it

	var options VideoOptions
	decoder := json.NewDecoder(bytes.NewReader(text))
	decoder.DisallowUnknownFields() // they are typos
	if err := decoder.Decode(&options); err == io.EOF {
		return VideoOptions{}, fmt.Errorf("read script %s: it is empty", path)
	} else if err != nil {
		return VideoOptions{}, fmt.Errorf("read script %s%s: %w", path, lineOf(err, text), err)
	}
	if _, err := decoder.Token(); err != io.EOF {
		return VideoOptions{}, fmt.Errorf("read script %s: there is something after its end", path)
	}

	folder, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		return VideoOptions{}, err
	}
	options.CharactersFolder = filepath.Join(folder, "characters")
	for i := range options.Data {
		evidence := &options.Data[i].Evidence
		if *evidence != "" && !filepath.IsAbs(*evidence) {
			*evidence = filepath.Join(folder, *evidence)
		}
	}
	return options, nil
}

// lineOf returns the line of text where a JSON error is, such as ":3", or
// nothing if it is unknown.
func lineOf(err error, text []byte) string {
	var offset int64
	if syntax, ok := errors.AsType[*json.SyntaxError](err); ok {
		offset = syntax.Offset
	} else if mismatch, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
		offset = mismatch.Offset
	} else {
		return ""
	}
	before := text[:min(offset, int64(len(text)))]
	return fmt.Sprintf(":%d", bytes.Count(before, []byte("\n"))+1)
}
