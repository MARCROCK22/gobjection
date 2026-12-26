package main

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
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
	examples := findFiles("examples", ".json")
	if len(examples) == 0 {
		t.Fatal("there are no examples")
	}
	for name, path := range examples {
		t.Run(name, func(t *testing.T) {
			options, err := readScript(path)
			if err != nil {
				t.Fatal(err)
			}
			if (options.AutoPose || options.AutoObjection) && !exists(networkPath) {
				t.Skip("the model is not downloaded")
			}
			if len(NewVideo(options).frames) == 0 {
				t.Error("it shows nothing")
			}
		})
	}
}

// writeNextTo writes files in the folder of a script.
func writeNextTo(t *testing.T, scriptPath string, files map[string][]byte) {
	t.Helper()
	for name, contents := range files {
		path := filepath.Join(filepath.Dir(scriptPath), name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, contents, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return contents
}

func TestCharactersOfTheScript(t *testing.T) {
	path := writeScript(t, `{"data": [
		{"kind": "dialog", "character_name": "gopher", "pose": "happy", "content": "Hi!"},
		{"kind": "animation", "character_name": "gopher", "animation_name": "gopher-jump"},
		{"kind": "dialog", "character_name": "phoenix", "content": "Who are you?"}
	]}`)
	gif := readFile(t, "assets/characters/phoenix/phoenix-normal-talk.gif")
	writeNextTo(t, path, map[string][]byte{
		"characters/gopher/config.toml":           []byte("display_name = \"Gopher\"\nlocation = \"center\"\ngender = \"male\"\n[sprites]\nneutral = [\"happy\"]"),
		"characters/gopher/gopher-happy-talk.gif": gif,
		"characters/gopher/gopher-jump.gif":       gif,
	})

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

func TestSoundsOfTheScript(t *testing.T) {
	path := writeScript(t, `{"data": [
		{"kind": "music", "content": "album/song"},
		{"kind": "sound", "content": "boing"},
		{"kind": "sound", "content": "meow"},
		{"kind": "sound", "content": "gavel"},
		{"kind": "gavel"},
		{"kind": "music", "content": "pursuit"},
		{"kind": "scene"}
	]}`)
	writeNextTo(t, path, map[string][]byte{
		"music/album/song.OGG": nil,
		"music/cover.jpg":      nil,
		"sounds/boing.mp3":     nil,
		"sounds/meow.wav":      nil, // there is one in the program too
	})
	options, err := readScript(path)
	if err != nil {
		t.Fatal(err)
	}
	video := NewVideo(options)
	own := filepath.ToSlash(filepath.Dir(path))
	var got []string
	for _, audio := range video.audios {
		got = append(got, audio.Path)
	}
	want := []string{
		own + "/sounds/boing.mp3",
		own + "/sounds/meow.wav",
		findSound("gavel"),
		findSound("gavel"),
		own + "/music/album/song.OGG",
		"assets/music/pursuit.mp3",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got the audios %q, want %q", got, want)
	}
	if _, ok := video.songs()["cover"]; ok {
		t.Error("an image is a song")
	}

	other := NewVideo(VideoOptions{})
	if _, ok := other.songs()["album/song"]; ok || other.sounds()["meow"] != findSound("meow") {
		t.Error("the sounds are in the videos of other scripts")
	}
}

func TestExclamationsOfTheScript(t *testing.T) {
	path := writeScript(t, `{"data": [
		{"kind": "scene"},
		{"kind": "exclamation", "content": "eureka", "character_name": "phoenix"},
		{"kind": "exclamation", "content": "eureka", "character_name": "maya"},
		{"kind": "exclamation", "content": "eureka"},
		{"kind": "exclamation", "content": "photo"},
		{"kind": "exclamation", "content": "objection", "character_name": "maya"}
	]}`)
	var wide bytes.Buffer
	if err := png.Encode(&wide, image.NewRGBA(image.Rect(0, 0, 800, 300))); err != nil {
		t.Fatal(err)
	}
	writeNextTo(t, path, map[string][]byte{
		"exclamations/eureka.gif":         readFile(t, "assets/exclamations/holdit.gif"),
		"exclamations/eureka.wav":         nil,
		"exclamations/eureka-phoenix.mp3": nil,
		"exclamations/objection-maya.wav": nil,
		"exclamations/photo.png":          wide.Bytes(),
	})
	options, err := readScript(path)
	if err != nil {
		t.Fatal(err)
	}
	video := NewVideo(options)
	own := filepath.ToSlash(filepath.Dir(path)) + "/exclamations/"
	want := []string{
		own + "eureka-phoenix.mp3",
		own + "eureka.wav",
		own + "eureka.wav",
		"assets/exclamations/objection-generic.wav",
		own + "objection-maya.wav",
	}
	if len(video.audios) != len(want) {
		t.Fatalf("got the audios %v, want %q", video.audios, want)
	}
	for i, audio := range video.audios {
		if audio.Path != want[i] {
			t.Errorf("the voice %d is %s, want %s", i, audio.Path, want[i])
		}
	}

	if got := framesWith(video, loadBubble(own + "eureka.gif").images[1]); len(got) == 0 {
		t.Error("the GIF is not shown")
	}
	photo := loadBubble(own + "photo.png").images[0]
	if got, want := photo.Bounds().Size(), image.Pt(sceneWidth, 96); got != want {
		t.Errorf("the photo has the size %v, want %v to fit in the scene", got, want)
	}
	var shaken []int
	for i, frame := range video.frames {
		if frame.Shake != (image.Point{}) {
			shaken = append(shaken, i)
		}
	}
	shown := framesWith(video, photo)
	if len(shown) < len(shakes) || !slices.Equal(shaken, shown[:len(shakes)]) {
		t.Errorf("the photo is in the frames %d and the ones that shake are %d", shown, shaken)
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
