package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeScript writes a script in a temporary folder and returns its path.
func writeScript(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "script.json")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestScriptOfTheReadme(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, after, _ := strings.Cut(string(readme), "```json")
	text, _, found := strings.Cut(after, "```")
	if !found {
		t.Fatal("the README has no script")
	}
	project, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	// The script is meant to be in the folder of the project.
	text = strings.ReplaceAll(text, `"assets/`, `"`+filepath.ToSlash(project)+`/assets/`)
	options, err := readScript(writeScript(t, text))
	if err != nil {
		t.Fatal(err)
	}
	if len(NewVideo(options).frames) == 0 {
		t.Error("it shows nothing")
	}
}

func TestExamples(t *testing.T) {
	paths, err := filepath.Glob("examples/*.json")
	if err != nil || len(paths) == 0 {
		t.Fatalf("there are no examples: %v", err)
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			options, err := readScript(path)
			if err != nil {
				t.Fatal(err)
			}
			if options.AutoPose && !exists(networkPath) {
				t.Skip("the model is not downloaded")
			}
			if len(NewVideo(options).frames) == 0 {
				t.Error("it shows nothing")
			}
		})
	}
}

func TestCharactersOfTheScript(t *testing.T) {
	path := writeScript(t, `{"data": [
		{"kind": "dialog", "character_name": "gopher", "pose": "happy", "content": "Hi!"},
		{"kind": "animation", "character_name": "gopher", "animation_name": "gopher-jump"},
		{"kind": "dialog", "character_name": "phoenix", "content": "Who are you?"}
	]}`)
	folder := filepath.Join(filepath.Dir(path), "characters", "gopher")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	gif, err := os.ReadFile("assets/characters/phoenix/phoenix-normal-talk.gif")
	if err != nil {
		t.Fatal(err)
	}
	for name, contents := range map[string][]byte{
		"config.toml":           []byte("display_name = \"Gopher\"\nlocation = \"center\"\ngender = \"male\"\n[sprites]\nneutral = [\"happy\"]"),
		"gopher-happy-talk.gif": gif,
		"gopher-jump.gif":       gif,
	} {
		if err := os.WriteFile(filepath.Join(folder, name), contents, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	options, err := readScript(path)
	if err != nil {
		t.Fatal(err)
	}
	video := NewVideo(options)
	if len(video.frames) == 0 {
		t.Error("it shows nothing")
	}
	if got := video.character("gopher").Name; got != "Gopher" {
		t.Errorf("the gopher is called %q", got)
	}
	if _, ok := NewVideo(VideoOptions{}).characters["gopher"]; ok {
		t.Error("the gopher is in the videos of other scripts")
	}
}

func TestReadScript(t *testing.T) {
	absolute := filepath.Join(t.TempDir(), "photo.png")
	path := writeScript(t, "\ufeff"+`{"data": [
		{"kind": "dialog", "character_name": "maya", "content": "ñandú", "evidence": "images/photo.png"},
		{"kind": "dialog", "content": "b", "evidence": "`+filepath.ToSlash(absolute)+`"},
		{"kind": "gavel", "times": 3}
	]}`)
	options, err := readScript(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(options.Data) != 3 {
		t.Fatalf("got %d entries, want 3", len(options.Data))
	}
	if got := options.Data[0]; got.CharacterName != "maya" || got.Content != "ñandú" {
		t.Errorf("got the dialog %+v", got)
	}
	if got, want := options.Data[0].Evidence, filepath.Join(filepath.Dir(path), "images", "photo.png"); got != want {
		t.Errorf("got the relative evidence %q, want %q", got, want)
	}
	if got := filepath.Clean(options.Data[1].Evidence); got != absolute {
		t.Errorf("got the absolute evidence %q, want %q", got, absolute)
	}
	if got := options.Data[2]; got.Times != 3 || got.Evidence != "" {
		t.Errorf("got the gavel %+v", got)
	}
}

func TestReadWrongScript(t *testing.T) {
	tests := map[string]struct{ text, want string }{
		"syntax":        {"{\"data\": [\n{\"kind\": \"gavel\"\n\"times\": 3}]}", "script.json:3: "},
		"type":          {"{\"data\": [\n{\"kind\": \"gavel\",\n\"times\": \"3\"}]}", "script.json:3: "},
		"unknown field": {`{"data": [{"kind": "gavel", "count": 3}]}`, `"count"`},
		"cut":           {`{"data": [`, "unexpected EOF"},
		"empty":         {" \n", "it is empty"},
		"extra":         {`{"data": []} {}`, "after its end"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := readScript(writeScript(t, test.text))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("got the error %v, want it to contain %q", err, test.want)
			}
		})
	}

	if _, err := readScript(filepath.Join(t.TempDir(), "missing.json")); !os.IsNotExist(err) {
		t.Errorf("got the error %v of a missing file", err)
	}
}
