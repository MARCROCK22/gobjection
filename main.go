package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"
)

func main() {
	log.SetFlags(0) // without the date
	// The sounds leave a lot of garbage at once. Collecting it twice as often
	// takes less memory, and is not slower.
	debug.SetGCPercent(50)
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: gobjection script.json [output.mp4]")
		fmt.Fprintln(os.Stderr, "The output is output.mp4 by default. README.md explains how to write a script.")
		flag.PrintDefaults()
	}
	download := flag.Bool("download-model", false, "download the model that auto_pose and auto_objection need (about 380 MB)")
	show := flag.String("show", "", "list and draw the poses and the animations of a `character`, given its name or its folder")
	flag.Parse()
	if *download {
		folder, err := enterProgramFolder()
		if err == nil {
			err = downloadModel()
		}
		if err != nil {
			log.Fatalf("Error: %v", err)
		}
		log.Printf("The model is ready in %s", filepath.Join(folder, modelFolder))
		return
	}
	if *show != "" && flag.NArg() == 0 {
		defer exitIfExplained()
		if err := showCharacter(*show); err != nil {
			log.Fatalf("Error: %v", err)
		}
		return
	}
	if *show != "" || flag.NArg() < 1 || flag.NArg() > 2 {
		flag.Usage()
		os.Exit(2)
	}
	scriptPath, outputPath := flag.Arg(0), "output.mp4"
	if flag.NArg() > 1 {
		outputPath = flag.Arg(1)
	}

	start := time.Now()
	options, err := readScript(scriptPath)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	absoluteOutputPath, err := filepath.Abs(outputPath)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	if _, err := enterProgramFolder(); err != nil {
		log.Fatalf("Error: %v", err)
	}

	defer exitIfExplained()
	video := NewVideo(options)
	log.Printf("Rendering %s...", outputPath)
	err = video.Save(absoluteOutputPath)
	if errors.Is(err, exec.ErrNotFound) {
		log.Fatal("Error: FFmpeg has to be installed and in the PATH.")
	}
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	log.Printf("Done in %.1f s", time.Since(start).Seconds())
}

// enterProgramFolder makes the folder of the assets and the model the current
// one, so that the program can be run from anywhere. It is the one of the
// executable, unless that one is temporary because of "go run".
func enterProgramFolder() (string, error) {
	current, err := os.Getwd()
	if err != nil {
		return "", err
	}
	executable, err := os.Executable()
	if err != nil {
		return "", err
	}
	if executable, err = filepath.EvalSymlinks(executable); err != nil {
		return "", err
	}
	folder, err := findProgramFolder(filepath.Dir(executable), current)
	if err != nil {
		return "", err
	}
	return folder, os.Chdir(folder)
}

// findProgramFolder returns the first of the folders that has the assets.
func findProgramFolder(folders ...string) (string, error) {
	for _, folder := range folders {
		if exists(filepath.Join(folder, charactersFolder)) {
			return folder, nil
		}
	}
	return "", fmt.Errorf("there is no %s in any of these folders: %s", charactersFolder, strings.Join(folders, ", "))
}

// exitIfExplained has to be deferred. It hides where a panic of log.Panicf
// happened, since it has already logged what is wrong with the script.
func exitIfExplained() {
	switch reason := recover().(type) {
	case nil:
	case string:
		os.Exit(1)
	default:
		panic(reason)
	}
}
