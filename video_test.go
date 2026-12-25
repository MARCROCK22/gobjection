package main

import (
	"image"
	"slices"
	"strings"
	"testing"
	"time"
)

const evidencePath = "assets/repo/gobjection.png"

func newVideo(data ...Data) *Video {
	return NewVideo(VideoOptions{Data: data})
}

// audiosOf returns the audios of a video that are the given sound effect.
func audiosOf(video *Video, sound string) []AudioInput {
	return slices.DeleteFunc(slices.Clone(video.audios), func(audio AudioInput) bool {
		return audio.Path != findSound(sound)
	})
}

// framesWith returns which frames of a video have an image.
func framesWith(video *Video, img image.Image) []int {
	var found []int
	for i, frame := range video.frames {
		if slices.ContainsFunc(frame.Scene[:], func(layer Layer) bool { return layer.Image == img }) {
			found = append(found, i)
		}
	}
	return found
}

func TestEverythingCanBeDrawn(t *testing.T) {
	video := newVideo(
		Data{Kind: "testimony", Content: "Testimonio"},
		Data{Kind: "music", Content: "pwr/trial"},
		Data{Kind: "scene"},
		Data{Kind: "exclamation", Content: "objection", CharacterName: "phoenix"},
		Data{Kind: "dialog", CharacterName: "phoenix", Content: "Hola", Evidence: evidencePath},
		Data{Kind: "dialog", CharacterName: "maya", Content: "Hola", Pan: true, Name: "真宵"},
		Data{Kind: "exclamation", Content: "ridiculous"},
		Data{Kind: "animation", CharacterName: "edgeworth", AnimationName: "edgeworth-damage", Pan: true},
		Data{Kind: "dialog", CharacterName: "edgeworth", Pose: "zoom", Content: "مرحبا", Evidence: evidencePath},
		Data{Kind: "sound", Content: "gallery"},
		Data{Kind: "gavel", Times: 3},
		Data{Kind: "verdict", Content: "Culpable", Guilty: true},
		Data{Kind: "verdict", Content: "No culpable"},
		Data{Kind: "verdict", Content: "مذنب"},
	)
	painter := NewPainter()
	for i, frame := range video.frames {
		if frame.Scene[0].Image == nil {
			t.Fatalf("the frame %d is empty", i)
		}
		painter.Paint(frame)
	}
}

func TestIntroIsOnlyShownWhenThePoseChanges(t *testing.T) {
	line := Data{Kind: "dialog", CharacterName: "ron", Pose: "shouting", Content: "¡No!"}
	once, twice := newVideo(line), newVideo(line, line)

	dialog := len(newVideo(Data{Kind: "dialog", CharacterName: "ron", Content: "¡No!"}).frames)
	intro := len(newVideo(Data{Kind: "animation", CharacterName: "ron", AnimationName: "ron-shouting-in"}).frames)
	if got := len(once.frames); got != intro+dialog {
		t.Errorf("one line has %d frames, want %d and the %d of the intro", got, dialog, intro)
	}
	if got := len(twice.frames); got != intro+2*dialog {
		t.Errorf("two lines have %d frames, want twice %d and the %d of the intro", got, dialog, intro)
	}
}

func TestEvidence(t *testing.T) {
	line := Data{Kind: "dialog", CharacterName: "phoenix", Content: "Mira", Evidence: evidencePath}
	without := Data{Kind: "dialog", CharacterName: "phoenix", Content: "Mira"}
	one := len(newVideo(without).frames)

	video := newVideo(line, line, without)
	if got := len(audiosOf(video, "evidenceshoop")); got != 1 {
		t.Errorf("the evidence appears %d times, want 1", got)
	}
	shown := framesWith(video, loadEvidence(evidencePath))
	first, last := shown[0], shown[len(shown)-1]
	if first == 0 || last >= 2*one || len(shown) != last-first+1 {
		t.Errorf("the evidence is shown from %d to %d in %d frames, but the lines have %d each", first, last, len(shown), one)
	}

	if enter := loadSprites("assets/evidence/evidence-in-right.gif"); !slices.Contains(framesWith(video, enter.images[0]), 0) {
		t.Error("the evidence does not slide in")
	}
	leave := loadSprites("assets/evidence/evidence-out-right.gif")
	if got := framesWith(video, leave.images[0]); len(got) == 0 || got[0] != last+1 {
		t.Errorf("the evidence starts to leave in the frames %d, want after %d", got, last)
	}

	thinking := line
	thinking.Pose = "thinking"
	if got := len(audiosOf(newVideo(line, thinking), "evidenceshoop")); got != 1 {
		t.Errorf("the evidence appears %d times when the pose changes, want 1", got)
	}

	fromTheRight := line
	fromTheRight.CharacterName = "edgeworth"
	if got := len(audiosOf(newVideo(line, fromTheRight), "evidenceshoop")); got != 2 {
		t.Errorf("the evidence changes of side %d times, want 2", got)
	}
}

func TestPan(t *testing.T) {
	line := func(name, pose string, pan bool) Data {
		return Data{Kind: "dialog", CharacterName: name, Pose: pose, Content: "Hola", Pan: pan}
	}
	const panFrames = 9
	tests := []struct {
		name string
		data []Data
		want int
	}{
		{"it cuts by default", []Data{line("phoenix", "", false), line("maya", "", false)}, 0},
		{"from the left to the center", []Data{line("phoenix", "", false), line("maya", "", true)}, panFrames},
		{"from the right to the left", []Data{line("edgeworth", "", false), line("phoenix", "", true)}, panFrames},
		{"nothing to pan from", []Data{line("phoenix", "", true)}, 0},
		{"the same place", []Data{line("maya", "", false), line("larry", "", true)}, 0},
		{"the judge is not in the panorama", []Data{line("judge", "", false), line("maya", "", true)}, 0},
		{"to a close-up", []Data{line("maya", "", false), line("phoenix", "zoom", true)}, 0},
	}
	background := loadImage("assets/bg/bg_main.png")
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := len(framesWith(newVideo(test.data...), background)); got != test.want {
				t.Errorf("got %d frames, want %d", got, test.want)
			}
		})
	}
}

func TestPanShowsWhoIsInEachPlace(t *testing.T) {
	video := newVideo(
		Data{Kind: "dialog", CharacterName: "phoenix", Content: "Hola"},
		Data{Kind: "dialog", CharacterName: "max", Pose: "toss1", Content: "Hola", Pan: true},
	)
	pan := framesWith(video, loadImage("assets/bg/bg_main.png"))
	left := video.frames[pan[0]-1].Scene[1].Image
	center := video.frames[pan[len(pan)-1]+1].Scene[1].Image
	for _, img := range []image.Image{left, center} {
		if got := framesWith(video, img); !containsAll(got, pan) {
			t.Errorf("a sprite is in the frames %d, want it in the whole pan, %d", got, pan)
		}
	}
}

func containsAll(got, want []int) bool {
	return !slices.ContainsFunc(want, func(i int) bool { return !slices.Contains(got, i) })
}

func TestDialogWithoutTextChangesNothing(t *testing.T) {
	line := Data{Kind: "dialog", CharacterName: "phoenix", Content: "Hola"}
	empty := Data{Kind: "dialog", CharacterName: "max", Pose: "toss1", Content: " \n", Pan: true, Evidence: evidencePath}
	got, want := newVideo(line, empty, line), newVideo(line, line)
	if !slices.Equal(got.frames, want.frames) || !slices.Equal(got.audios, want.audios) {
		t.Errorf("got %d frames and %d sounds, want the same %d and %d as without it",
			len(got.frames), len(got.audios), len(want.frames), len(want.audios))
	}
}

func TestCloseUps(t *testing.T) {
	lines := loadImage("assets/bg/bg_action.png")
	for _, data := range []Data{
		{Kind: "dialog", CharacterName: "godot", Pose: "zoom", Content: "Hola"},
		{Kind: "animation", CharacterName: "godot", AnimationName: "godot-zoom"},
	} {
		video := newVideo(data)
		if got := len(framesWith(video, lines)); got != len(video.frames) {
			t.Errorf("a %s has lines behind in %d of %d frames", data.Kind, got, len(video.frames))
		}
		if got := framesWith(video, loadImage("assets/fg/aj_bench_right.png")); len(got) > 0 {
			t.Errorf("a %s has a bench in the frames %d", data.Kind, got)
		}
	}
}

func TestTestimonyBlinks(t *testing.T) {
	scene := Data{Kind: "scene"} // 36 frames
	video := newVideo(scene, Data{Kind: "testimony", Content: "Testimonio"}, scene, Data{Kind: "testimony"}, scene)
	var shown []int
	for i, frame := range video.frames {
		if frame.Scene[labelLayer].Image != nil {
			shown = append(shown, i-36)
		}
	}
	// It is hidden from 1430 to 1770 ms.
	want := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 32, 33, 34, 35}
	if !slices.Equal(shown, want) {
		t.Errorf("it is shown in the frames %d, want %d", shown, want)
	}
	if got := audiosOf(video, "testimony"); len(got) != 1 || got[0].OffsetMs != 2_000 {
		t.Errorf("it sounds in %v, want only once at 2000 ms", got)
	}
}

func TestGavelShakesWhenItSounds(t *testing.T) {
	video := newVideo(Data{Kind: "gavel", Times: 3})
	slams := audiosOf(video, "gavel")
	if len(slams) != 3 {
		t.Fatalf("it sounds %d times, want 3", len(slams))
	}
	impact := loadImage("assets/gavel_slam/gavel_slam_gavel_3.png")
	for _, slam := range slams {
		i := framesBefore(slam.OffsetMs)
		if frame := video.frames[i]; frame.Shake != shakes[0] || frame.Scene[0].Image != impact {
			t.Errorf("nothing hits at %d ms", slam.OffsetMs)
		}
	}
}

func TestVerdictSlams(t *testing.T) {
	tests := []struct {
		text   string
		guilty bool
		want   int
	}{
		{"Culpable", true, 8},
		{"Muy culpable", true, 11},
		{"No culpable", false, 2},
		{"유죄 확정", false, 1}, // in another font
		{" ", true, 0},
	}
	for _, test := range tests {
		video := newVideo(Data{Kind: "verdict", Content: test.text, Guilty: test.guilty})
		if got := len(audiosOf(video, "guilty")); got != test.want {
			t.Errorf("%q slams %d times, want %d", test.text, got, test.want)
		}
	}
}

func TestSoundsOfDialog(t *testing.T) {
	video := newVideo(Data{Kind: "dialog", CharacterName: "maya", Content: "Hola a todos"})
	if got := len(audiosOf(video, "blipfemale")); got != 6 { // every two characters
		t.Errorf("there are %d blips, want 6", got)
	}
	if got := audiosOf(video, "pichoop"); len(got) != 1 || got[0].OffsetMs+pageSoundMs != video.durationMs() {
		t.Errorf("the page is turned in %v, want at the end, %d ms", got, video.durationMs())
	}
}

func TestMusicPlaysUntilTheNextOne(t *testing.T) {
	scene := Data{Kind: "scene"} // 2 seconds
	video := newVideo(
		scene,
		Data{Kind: "music", Content: "pwr/trial"},
		scene, scene,
		Data{Kind: "music", Content: "pursuit"},
		scene,
		Data{Kind: "music"},
		scene,
	)
	want := []AudioInput{
		{Path: "assets/music/pwr/trial.mp3", OffsetMs: 2_000, Duration: 4 * time.Second, Volume: songVolume},
		{Path: "assets/music/pursuit.mp3", OffsetMs: 6_000, Duration: 2 * time.Second, Volume: songVolume},
	}
	if !slices.Equal(video.audios, want) {
		t.Errorf("got %v, want %v", video.audios, want)
	}
}

func TestExclamationVoice(t *testing.T) {
	tests := []struct{ content, character, want string }{
		{"objection", "phoenix", "assets/exclamations/objection-phoenix.mp3"},
		{"holdit", "mia", "assets/exclamations/holdit-mia.wav"},
		{"takethat", "maya", "assets/exclamations/objection-generic.wav"},
		{"ridiculous", "", "assets/exclamations/objection-generic.wav"},
	}
	for _, test := range tests {
		video := newVideo(Data{Kind: "exclamation", Content: test.content, CharacterName: test.character})
		if got := video.audios[0].Path; got != test.want {
			t.Errorf("%s of %q: got %s, want %s", test.content, test.character, got, test.want)
		}
	}
}

func TestCuesHappenAlongWithTheSound(t *testing.T) {
	video := newVideo(
		Data{Kind: "scene"},
		Data{Kind: "animation", CharacterName: "maya", AnimationName: "maya-shock"},
	)
	sound := audiosOf(video, "stab")[0]
	if want := 2_000 + 160; sound.OffsetMs != want {
		t.Errorf("it sounds at %d ms, want %d", sound.OffsetMs, want)
	}
	flash := framesWith(video, flashes[0])
	if want := []int{39}; !slices.Equal(flash, want) { // the first frame after 2160 ms
		t.Errorf("it flashes in the frames %d, want %d", flash, want)
	}
}

func TestUnknownNamesAreExplained(t *testing.T) {
	tests := []struct {
		name string
		data Data
		want string // something that does exist
	}{
		{"character", Data{Kind: "dialog", CharacterName: "fénix"}, "phoenix"},
		{"pose", Data{Kind: "dialog", CharacterName: "phoenix", Pose: "?"}, "thinking"},
		{"animation", Data{Kind: "animation", CharacterName: "phoenix", AnimationName: "?"}, "phoenix-deskslam"},
		{"location", Data{Kind: "scene", Location: "?"}, "counsel"},
		{"song", Data{Kind: "music", Content: "?"}, "jfa/press"},
		{"sound", Data{Kind: "sound", Content: "?"}, "gavel"},
		{"exclamation", Data{Kind: "exclamation", Content: "?"}, "holdit"},
		{"voice", Data{Kind: "exclamation", Content: "holdit", CharacterName: "?"}, "phoenix"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			defer func() {
				if message, _ := recover().(string); !strings.Contains(message, test.want) {
					t.Errorf("got %q, want the names that there are", message)
				}
			}()
			newVideo(test.data)
		})
	}
}
