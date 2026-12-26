package main

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// objections makes a video of these entries and returns the text of the dialogs
// that start with an automatic shout.
func objections(entries ...Data) (*Video, []string) {
	video := newVideo()
	video.autoObjection = true
	video.guessOf = guessForTests
	var shouted []string
	for _, data := range entries {
		before := len(audiosIn(video, exclamationsFolder))
		video.add(data)
		if data.Kind == "dialog" && len(audiosIn(video, exclamationsFolder)) > before {
			shouted = append(shouted, data.Content)
		}
	}
	video.endSong()
	return video, shouted
}

// audiosIn returns the audios of a video whose files are in a folder.
func audiosIn(video *Video, folder string) []AudioInput {
	return slices.DeleteFunc(slices.Clone(video.audios), func(audio AudioInput) bool {
		return !strings.HasPrefix(audio.Path, folder)
	})
}

func says(character, text string) Data {
	return Data{Kind: "dialog", CharacterName: character, Content: text}
}

func TestAutoObjection(t *testing.T) {
	calm := []Data{says("phoenix", "so 1"), says("larry", "so 2")}
	tests := []struct {
		name    string
		entries []Data
		want    []string
	}{
		{"somebody answers something negative", append(calm, says("phoenix", "bad")), []string{"bad"}},
		{"it is in bold", append(calm, says("phoenix", "**bad**")), []string{"**bad**"}},
		{"it is positive", append(calm, says("phoenix", "good")), nil},
		{"the model is not sure", append(calm, says("phoenix", "maybe bad")), nil},
		{"the video has just started", []Data{says("phoenix", "bad 1"), says("larry", "bad 2")}, nil},
		{"nobody else has spoken", append(calm, says("larry", "bad")), nil},
		{"two people share a character", append(calm, Data{Kind: "dialog", CharacterName: "larry", Name: "Leo", Content: "bad"}), []string{"bad"}},
		{"the judge says it", append(calm, says("judge", "bad")), nil},
		{"there is no text", append(calm, says("phoenix", " ")), nil},
		{"there are many in a row", append(calm, says("phoenix", "bad 1"), says("larry", "bad 2"), says("phoenix", "bad 3"), says("larry", "bad 4")), []string{"bad 1", "bad 4"}},
		{"the script has just shouted", append(calm, Data{Kind: "exclamation", Content: "holdit"}, says("phoenix", "bad 1"), says("larry", "bad 2"), says("phoenix", "bad 3"), says("larry", "bad 4")), []string{"bad 4"}},
	}
	for _, test := range tests {
		if _, got := objections(slices.Clone(test.entries)...); !slices.Equal(got, test.want) {
			t.Errorf("when %s, there are shouts before %q, want %q", test.name, got, test.want)
		}
	}

	video, _ := objections(append(calm, says("phoenix", "bad"))...)
	if got, want := audiosIn(video, exclamationsFolder), exclamationsFolder+"/objection-phoenix.mp3"; got[0].Path != want {
		t.Errorf("the voice is %s, want %s", got[0].Path, want)
	}
	video = newVideo(append(calm, says("phoenix", "bad"))...)
	if len(audiosIn(video, exclamationsFolder)) != 0 {
		t.Error("it shouts without auto_objection")
	}
}

func TestAutoObjectionChangesTheMusic(t *testing.T) {
	songsOf := func(first string) []AudioInput {
		video, _ := objections(Data{Kind: "music", Content: first}, says("phoenix", "so 1"), says("larry", "so 2"), says("phoenix", "bad"), says("larry", "so 3"))
		return audiosIn(video, "assets/music")
	}

	songs := songsOf("tat/cross-moderato")
	if len(songs) != 2 || songs[0].Path != "assets/music/tat/cross-moderato.mp3" || songs[1].Path != "assets/music/tat/objection.mp3" {
		t.Fatalf("the songs are %v", songs)
	}
	silence := time.Duration(songs[1].OffsetMs)*time.Millisecond - songs[0].Duration
	if silence < exclamationMs*time.Millisecond-100*time.Millisecond || silence > exclamationMs*time.Millisecond+100*time.Millisecond {
		t.Errorf("the music stops for %v, want while it shouts", silence)
	}

	for _, song := range []string{"pwr/press", "pwr/objection", "pursuit", "cross-moderato", ""} {
		if songs := songsOf(song); song == "" && len(songs) != 0 || song != "" && len(songs) != 1 {
			t.Errorf("after a shout, the music %q changes: %v", song, songs)
		}
	}
}
