package main

import (
	"cmp"
	"log"
	"math"
	"path/filepath"
	"sync"
	"time"
)

const (
	fps     = 18
	frameMs = 1_000.0 / fps

	emptySceneMs = 2_000
	pageSoundMs  = 163 // length of the sound of turning a page
	songVolume   = 0.5 // so that the other sounds are heard over it
)

// Video is the timeline of a script: what to show on every frame and which
// sounds to play.
type Video struct {
	frames []Frame
	audios []AudioInput

	// The paths of what the script can use, by name. What may be in a big folder
	// is only looked for when it is used.
	characters map[string]string // the paths are the ones of their configs
	sounds     func() map[string]string
	songs      func() map[string]string
	bubbles    func() map[string]string
	voices     func() map[string]string // such as "objection-phoenix"

	places map[string]Place
	camera Camera // where the last frame left it

	// What is decided from the sentiment of the texts. guessOf is nil if nothing is.
	autoPose      bool
	autoObjection bool
	guessOf       func(text string) Guess

	speaker           Speaker // of the last dialog
	dialogsSinceShout int     // or since the start

	// What started at some point of the timeline and has not ended yet. It is
	// not in the frames nor in the audios until it does.
	evidence  Evidence
	testimony Testimony
	song      Song
}

// Song is music that plays in the background from startMs on.
type Song struct {
	name    string // such as "pwr/trial"
	path    string
	startMs int
}

func NewVideo(options VideoOptions) *Video {
	video := &Video{
		places:        findPlaces(cmp.Or(options.Bench, "aj")),
		camera:        NewCamera(),
		autoPose:      options.AutoPose,
		autoObjection: options.AutoObjection,
	}
	video.findFiles(options.Folder)
	if options.AutoPose || options.AutoObjection {
		video.guessOf = memoize(sentimentModel().guessOf)
	}
	for i, data := range options.Data {
		video.addEntry(i+1, data)
	}
	video.endEvidence()
	video.endTestimony()
	video.endSong()
	return video
}

// findFiles finds what the script can use: what the program has and what there
// is in the folder of the script.
func (v *Video) findFiles(folder string) {
	v.characters = findCharacters(charactersFolder, customCharactersFolder, filepath.Join(folder, "characters"))
	v.sounds = sync.OnceValue(func() map[string]string {
		return addOwn(sounds(), filepath.Join(folder, "sounds"), audioExtensions)
	})
	v.songs = sync.OnceValue(func() map[string]string {
		return addOwn(findFiles(songsFolder, audioExtensions...), filepath.Join(folder, "music"), audioExtensions)
	})
	exclamations := filepath.Join(folder, "exclamations")
	v.bubbles = sync.OnceValue(func() map[string]string {
		return addOwn(findFiles(exclamationsFolder, bubbleExtensions...), exclamations, bubbleExtensions)
	})
	v.voices = sync.OnceValue(func() map[string]string {
		return addOwn(findFiles(exclamationsFolder, audioExtensions...), exclamations, audioExtensions)
	})
}

// addEntry adds an entry of the script. If it is wrong, it logs which one is.
func (v *Video) addEntry(number int, data Data) {
	defer func() {
		if reason := recover(); reason != nil {
			log.Printf("it happened in the entry %d of the script, a %q", number, data.Kind)
			panic(reason)
		}
	}()
	v.add(data)
}

func (v *Video) add(data Data) {
	switch data.Kind {
	case "dialog":
		v.addDialog(data)
	case "animation":
		v.addAnimation(data)
	case "exclamation":
		v.addExclamation(data)
	case "scene":
		v.addEmptyScene(data)
	case "evidence":
		v.addPhoto(data)
	case "gavel":
		v.addGavel(data)
	case "verdict":
		v.addVerdict(data)
	case "testimony":
		v.endTestimony()
		v.startTestimony(data.Content)
	case "music":
		v.endSong()
		v.startSong(data.Content)
	case "sound":
		v.addAudio(choose("sound", v.sounds(), data.Content), v.durationMs())
	default:
		log.Panicf("unknown data kind: %s", data.Kind)
	}
}

func (v *Video) character(name string) *Character {
	return loadCharacter(choose("character", v.characters, name))
}

func (v *Video) addAnimation(data Data) {
	character := v.character(data.CharacterName)
	sprites := character.animation(data.AnimationName)

	v.endEvidence()
	shot := Shot{
		Location: cmp.Or(data.Location, character.Location),
		CloseUp:  isCloseUp(data.AnimationName),
	}
	if data.Pan {
		v.pan(shot, sprites)
	}
	v.play(shot, data.AnimationName, sprites)
}

// play shows a whole animation once, with its cues.
func (v *Video) play(shot Shot, name string, sprites *Sprites) {
	startMs := v.durationMs()
	for elapsedMs := 0.0; ; elapsedMs += frameMs {
		sprite, ok := sprites.at(elapsedMs)
		if !ok {
			break
		}
		v.frames = append(v.frames, Frame{Scene: v.shoot(shot, sprite, elapsedMs)})
	}

	for _, cue := range cues[name] {
		cueMs := startMs + cue.AtMs
		v.addAudio(findSound(cue.Sound), cueMs)
		if cue.Flash {
			v.flash(cueMs)
		}
		if cue.Shake {
			v.shake(cueMs)
		}
	}
}

func (v *Video) addDialog(data Data) {
	character := v.character(data.CharacterName)
	pose := character.pose(data.Pose)
	if data.Pose == "" && v.autoPose {
		pose = character.poseFor(v.guessOf(withoutMarks(data.Content)).Sentiment, data.Content)
	}
	shot := Shot{
		Location: cmp.Or(data.Location, character.Location),
		Pose:     pose,
		CloseUp:  pose.CloseUp,
	}
	pages := paginate(textFont(), data.Content)
	if len(pages) == 0 {
		return
	}

	if v.objects(data, character) {
		v.addObjection(data.CharacterName)
	}
	v.speaker = speakerOf(data)
	v.dialogsSinceShout++

	if v.camera.shot.Location != shot.Location || v.evidence.path != data.Evidence {
		v.endEvidence()
	}
	if v.camera.shot != shot {
		start := pose.idle()
		if pose.Intro != "" {
			start = character.animation(pose.Intro)
		}
		if data.Pan {
			v.pan(shot, start)
		}
		if pose.Intro != "" {
			v.play(shot, pose.Intro, start)
		}
	}
	if v.evidence.path == "" && data.Evidence != "" {
		v.startEvidence(data.Evidence, shot.Location)
	}

	nametag := loadNametag(cmp.Or(singleLine(data.Name), character.Name))

	elapsedMs := 0.0
	addFrame := func(sprites *Sprites, page Page, typed int, finished bool) {
		scene := v.shoot(shot, sprites.loopAt(elapsedMs), elapsedMs)
		scene.addTextbox(nametag)
		if finished {
			scene.addArrow(page.RTL, elapsedMs)
		}
		frame := Frame{Scene: scene, Page: page, Typed: typed}
		if page.Styles.move() {
			frame.ElapsedMs = elapsedMs
		}
		v.frames = append(v.frames, frame)
		elapsedMs += frameMs
	}

	for _, page := range pages {
		steps := page.typingSteps()
		letters := len(steps) - 1
		v.addBlips(character.Blip, letters)

		for typingMs := 0.0; ; typingMs += frameMs {
			typed := int(typingMs / typingSpeedMs)
			if typed >= letters {
				break
			}
			addFrame(pose.talk(), page, steps[typed], false)
		}

		// The step that completes the text has no frame of its own: the
		// character is already idle by then.
		elapsedMs += frameMs
		for range int(pageIdleMs / frameMs) {
			addFrame(pose.idle(), page, steps[letters], true)
		}
		v.addAudio(findSound("pichoop"), v.durationMs()-pageSoundMs)
	}
}

func (v *Video) addEmptyScene(data Data) {
	v.endEvidence()
	shot := Shot{Location: cmp.Or(data.Location, "court")}
	for elapsedMs := range framesIn(emptySceneMs) {
		v.frames = append(v.frames, Frame{Scene: v.shoot(shot, nil, elapsedMs)})
	}
}

// addBlips plays a blip for every two letters typed from now on.
func (v *Video) addBlips(path string, letters int) {
	startMs := v.durationMs()
	for i := range letters / 2 {
		v.addAudio(path, startMs+(2*i+1)*typingSpeedMs)
	}
}

func (v *Video) addAudio(path string, offsetMs int) {
	v.audios = append(v.audios, AudioInput{Path: path, OffsetMs: offsetMs, Volume: 1})
}

func (v *Video) startSong(name string) {
	if name != "" {
		v.song = Song{name: name, path: choose("song", v.songs(), name), startMs: v.durationMs()}
	}
}

func (v *Video) endSong() {
	lengthMs := v.durationMs() - v.song.startMs
	if v.song.path != "" && lengthMs > 0 {
		v.audios = append(v.audios, AudioInput{
			Path:     v.song.path,
			OffsetMs: v.song.startMs,
			Duration: time.Duration(lengthMs) * time.Millisecond,
			Volume:   songVolume,
		})
	}
	v.song = Song{}
}

// durationMs is the length of the video so far.
func (v *Video) durationMs() int {
	return int(float64(len(v.frames)) * 1_000 / fps)
}

// framesFrom returns the frames that there are from ms on, up to count.
func (v *Video) framesFrom(ms, count int) []*Frame {
	var frames []*Frame
	start := framesBefore(ms)
	for i := start; i < min(start+count, len(v.frames)); i++ {
		frames = append(frames, &v.frames[i])
	}
	return frames
}

// framesBefore returns how many frames start before ms.
func framesBefore(ms int) int {
	return (ms*fps + 999) / 1_000 // rounded up
}

// framesIn returns the moments of the frames that are shown for ms.
func framesIn(ms int) func(yield func(elapsedMs float64) bool) {
	return func(yield func(float64) bool) {
		for i := range int(math.Round(float64(ms) / frameMs)) {
			if !yield(float64(i) * frameMs) {
				return
			}
		}
	}
}
