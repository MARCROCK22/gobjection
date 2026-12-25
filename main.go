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
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Uso: gobjection guion.json [salida.mp4]")
		fmt.Fprintln(os.Stderr, "La salida es output.mp4 si no se indica otra. Las opciones del guion están en struct.go.")
		flag.PrintDefaults()
	}
	download := flag.Bool("download-model", false, "descarga el modelo que necesita auto_pose (unos 380 MB)")
	flag.Parse()
	if *download {
		if err := downloadModel(); err != nil {
			log.Fatalf("Error: %v", err)
		}
		log.Printf("El modelo está listo en %s", modelFolder)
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
	err = NewVideo(options).Save(outputPath)
	if errors.Is(err, exec.ErrNotFound) {
		log.Fatal("Error: Asegúrate de tener FFmpeg instalado y en el PATH.")
	}
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	log.Printf("¡Éxito! Video renderizado en %s", time.Since(start))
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
