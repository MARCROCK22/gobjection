package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestDownloadMissing(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.URL.Path != "/file" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, "hello")
	}))
	defer server.Close()
	const sum = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824" // of "hello"

	folder := t.TempDir()
	path := filepath.Join(folder, "file")
	if err := downloadMissing(path, server.URL+"/other", sum); err == nil {
		t.Error("a file that does not exist was downloaded")
	}
	if err := downloadMissing(path, server.URL+"/file", "0"+sum[1:]); err == nil {
		t.Error("a file with another content was accepted")
	}
	if files, _ := os.ReadDir(folder); len(files) != 0 {
		t.Errorf("the failed downloads left %v", files)
	}

	requests = 0
	for range 2 {
		if err := downloadMissing(path, server.URL+"/file", sum); err != nil {
			t.Fatal(err)
		}
	}
	if text, _ := os.ReadFile(path); string(text) != "hello" || requests != 1 {
		t.Errorf("got %q after %d requests", text, requests)
	}
}

func TestExtract(t *testing.T) {
	folder := t.TempDir()
	zipPath, tgzPath := filepath.Join(folder, "a.zip"), filepath.Join(folder, "a.tgz")
	contents := map[string]string{"a/other": "no", "a/lib/library": "yes"}

	create := func(path string, write func(*os.File) error) {
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if err := write(file); err != nil {
			t.Fatal(err)
		}
	}
	create(zipPath, func(file *os.File) error {
		archive := zip.NewWriter(file)
		for name, text := range contents {
			entry, err := archive.Create(name)
			if err != nil {
				return err
			}
			fmt.Fprint(entry, text)
		}
		return archive.Close()
	})
	create(tgzPath, func(file *os.File) error {
		compressed := gzip.NewWriter(file)
		archive := tar.NewWriter(compressed)
		for name, text := range contents {
			if err := archive.WriteHeader(&tar.Header{Name: "./" + name, Mode: 0o644, Size: int64(len(text))}); err != nil {
				return err
			}
			fmt.Fprint(archive, text)
		}
		if err := archive.Close(); err != nil {
			return err
		}
		return compressed.Close()
	})

	for archivePath, extract := range map[string]func(archivePath, name, path string) error{zipPath: extractZip, tgzPath: extractTgz} {
		path := archivePath + ".library"
		if err := extract(archivePath, "a/lib/missing", path); err == nil || exists(path) {
			t.Errorf("%s: a missing file was extracted", archivePath)
		}
		if err := extract(archivePath, "a/lib/library", path); err != nil {
			t.Errorf("%s: %v", archivePath, err)
		}
		if text, _ := os.ReadFile(path); string(text) != "yes" {
			t.Errorf("%s: got %q", archivePath, text)
		}
	}
}
