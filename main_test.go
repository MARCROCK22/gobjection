package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindProgramFolder(t *testing.T) {
	create := func(subfolder string) string {
		folder := t.TempDir()
		if err := os.MkdirAll(filepath.Join(folder, subfolder), 0o755); err != nil {
			t.Fatal(err)
		}
		return folder
	}
	program, other := create(charactersFolder), create(charactersFolder)
	website := create("assets/images") // "assets" is a common name

	tests := map[string]struct {
		folders []string
		want    string
	}{
		"both":           {[]string{program, other}, program},
		"only the last":  {[]string{website, program}, program},
		"only the first": {[]string{program, website}, program},
	}
	for name, test := range tests {
		if got, err := findProgramFolder(test.folders...); got != test.want || err != nil {
			t.Errorf("%s: got %q and the error %v, want %q", name, got, err, test.want)
		}
	}
	if got, err := findProgramFolder(website, t.TempDir()); err == nil {
		t.Errorf("got %q, but no folder has the assets", got)
	}
}
