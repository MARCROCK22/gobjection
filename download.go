package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	modelFolder   = "models/sentiment"
	tokenizerPath = modelFolder + "/tokenizer.json"
	networkPath   = modelFolder + "/model.onnx"

	// A fixed version, so that the files are always the same.
	modelURL = "https://huggingface.co/onnx-community/twitter-xlm-roberta-base-sentiment-ONNX/resolve/3112e85dea04f0019bf01282916588e3c9dd9bc8/"

	// Newer versions of ONNX Runtime send data about their use to Microsoft.
	libraryVersion = "1.23.2"
	libraryURL     = "https://github.com/microsoft/onnxruntime/releases/download/v" + libraryVersion + "/"
)

// Library is ONNX Runtime, which runs the model, for some system.
type Library struct {
	archive string // without its extension, which is the name of its folder as well
	file    string // inside of that folder
	sha256  string // of the archive
}

var libraries = map[string]Library{
	"windows/amd64": {"onnxruntime-win-x64-" + libraryVersion, "lib/onnxruntime.dll", "0b38df9af21834e41e73d602d90db5cb06dbd1ca618948b8f1d66d607ac9f3cd"},
	"windows/arm64": {"onnxruntime-win-arm64-" + libraryVersion, "lib/onnxruntime.dll", "1cfe88b6435df3b5fb0e9f6bd7d6f5df1e887b6174de7f6e2a47bab956f3f168"},
	"linux/amd64":   {"onnxruntime-linux-x64-" + libraryVersion, "lib/libonnxruntime.so." + libraryVersion, "1fa4dcaef22f6f7d5cd81b28c2800414350c10116f5fdd46a2160082551c5f9b"},
	"linux/arm64":   {"onnxruntime-linux-aarch64-" + libraryVersion, "lib/libonnxruntime.so." + libraryVersion, "7c63c73560ed76b1fac6cff8204ffe34fe180e70d6582b5332ec094810241e5c"},
	"darwin/amd64":  {"onnxruntime-osx-x86_64-" + libraryVersion, "lib/libonnxruntime." + libraryVersion + ".dylib", "d10359e16347b57d9959f7e80a225a5b4a66ed7d7e007274a15cae86836485a6"},
	"darwin/arm64":  {"onnxruntime-osx-arm64-" + libraryVersion, "lib/libonnxruntime." + libraryVersion + ".dylib", "b4d513ab2b26f088c66891dbbc1408166708773d7cc4163de7bdca0e9bbb7856"},
}

func libraryPath() string {
	switch runtime.GOOS {
	case "windows":
		return modelFolder + "/onnxruntime.dll"
	case "darwin":
		return modelFolder + "/libonnxruntime.dylib"
	default:
		return modelFolder + "/libonnxruntime.so"
	}
}

// downloadModel downloads what SentimentModel needs, except for the files that
// are already there.
func downloadModel() error {
	system := runtime.GOOS + "/" + runtime.GOARCH
	library, ok := libraries[system]
	if !ok {
		return fmt.Errorf("the model is not available for %s", system)
	}
	if err := os.MkdirAll(modelFolder, 0o755); err != nil {
		return err
	}
	return errors.Join(
		downloadMissing(tokenizerPath, modelURL+"tokenizer.json", "b74659c780d49afad7a7b9799868f75cbd3014fb6c34956e85a793028d38094a"),
		downloadMissing(networkPath, modelURL+"onnx/model_quantized.onnx", "6c7c4e804129149d58eb1d11a576129f4270f46134dd074315b8aea05d178e20"),
		library.download(libraryPath()),
	)
}

func (l Library) download(path string) error {
	if exists(path) {
		return nil
	}
	extension, extract := ".tgz", extractTgz
	if strings.HasSuffix(l.file, ".dll") {
		extension, extract = ".zip", extractZip
	}
	archivePath := filepath.Join(modelFolder, l.archive+extension)
	if err := downloadMissing(archivePath, libraryURL+l.archive+extension, l.sha256); err != nil {
		return err
	}
	if err := extract(archivePath, l.archive+"/"+l.file, path); err != nil {
		return fmt.Errorf("extract %s: %w", archivePath, err)
	}
	return os.Remove(archivePath)
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// downloadMissing downloads a file if it is not there. Its contents must have
// the given SHA-256.
func downloadMissing(path, url, sum string) error {
	if exists(path) {
		return nil
	}
	response, err := http.Get(url)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: %s", url, response.Status)
	}

	log.Printf("Downloading %s (%d MB)...", filepath.Base(path), response.ContentLength/1_000_000)
	hash := sha256.New()
	return writeFile(path, io.TeeReader(response.Body, hash), func() error {
		if got := hex.EncodeToString(hash.Sum(nil)); got != sum {
			return fmt.Errorf("download %s: its SHA-256 is %s instead of %s", url, got, sum)
		}
		return nil
	})
}

// writeFile writes a file that only appears at path once it is complete and
// check, which is optional, accepts it.
func writeFile(path string, contents io.Reader, check func() error) error {
	file, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.part")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name()) // there is nothing to remove if it gets renamed

	_, err = io.Copy(file, contents)
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	if check != nil {
		if err := check(); err != nil {
			return err
		}
	}
	return os.Rename(file.Name(), path)
}

func extractZip(archivePath, name, path string) error {
	archive, err := zip.OpenReader(archivePath)
	if err != nil {
		return err
	}
	defer archive.Close()
	file, err := archive.Open(name)
	if err != nil {
		return err
	}
	defer file.Close()
	return writeFile(path, file, nil)
}

func extractTgz(archivePath, name, path string) error {
	file, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer file.Close()
	uncompressed, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	archive := tar.NewReader(uncompressed)
	for {
		header, err := archive.Next()
		if err == io.EOF {
			return fmt.Errorf("there is no %s", name)
		}
		if err != nil {
			return err
		}
		if strings.TrimPrefix(header.Name, "./") == name {
			return writeFile(path, archive, nil)
		}
	}
}
