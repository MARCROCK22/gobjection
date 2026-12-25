package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"
)

func main() {
	log.SetFlags(0) // without the date
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: gobjection script.json [output.mp4]")
		fmt.Fprintln(os.Stderr, "The output is output.mp4 by default. The options of the script are in struct.go.")
		flag.PrintDefaults()
	}
	download := flag.Bool("download-model", false, "download the model that auto_pose needs (about 380 MB)")
	flag.Parse()
	if *download {
		if err := downloadModel(); err != nil {
			log.Fatalf("Error: %v", err)
		}
		log.Printf("The model is ready in %s", modelFolder)
		return
	}
	if flag.NArg() < 1 || flag.NArg() > 2 {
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

	defer exitIfExplained()
	video := NewVideo(options)
	log.Printf("Rendering %s...", outputPath)
	err = video.Save(outputPath)
	if errors.Is(err, exec.ErrNotFound) {
		log.Fatal("Error: FFmpeg has to be installed and in the PATH.")
	}
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	log.Printf("Done in %.1f s", time.Since(start).Seconds())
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
