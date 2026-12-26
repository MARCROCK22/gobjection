package main

import (
	"hash/fnv"
	"log"
	"maps"
	"path"
	"strings"
	"sync"

	"github.com/BurntSushi/toml"
)

const (
	charactersFolder       = "assets/characters"        // the ones of the games
	customCharactersFolder = "assets/custom_characters" // any others; it may not exist
)

// Character is someone who can appear in a video.
type Character struct {
	Name       string // the one shown when they talk
	Location   string // where they usually are
	Blip       string // sound played while they talk
	Poses      map[string]*Pose
	Animations map[string]string // GIFs that are shown once

	defaultPose string
	moods       map[Sentiment][]string // poses for each sentiment; may be empty
}

// Pose is a way to look while on screen.
type Pose struct {
	TalkGif   string
	IdleGif   string
	StillIdle bool   // only the first image of IdleGif is used
	Intro     string // animation shown before the pose; may be empty
	CloseUp   bool   // the face fills the screen
}

func (p *Pose) talk() *Sprites {
	return loadSprites(p.TalkGif)
}

func (p *Pose) idle() *Sprites {
	sprites := loadSprites(p.IdleGif)
	if p.StillIdle {
		return sprites.still()
	}
	return sprites
}

// findCharacters returns the paths of the configs of the characters that there
// are in some folders. Each one has its own subfolder.
func findCharacters(folders ...string) map[string]string {
	configs := make(map[string]string)
	for _, folder := range folders {
		if !exists(folder) {
			continue
		}
		for name, path := range findFiles(folder, ".toml") {
			character, isConfig := strings.CutSuffix(name, "/config")
			if !isConfig {
				continue
			}
			if other, ok := configs[character]; ok {
				log.Panicf("there are two characters with the name %q: %s and %s", character, other, path)
			}
			configs[character] = path
		}
	}
	return configs
}

// loadCharacter loads a character from the path of its config.
var loadCharacter = memoize(func(configPath string) *Character {
	var config struct {
		DisplayName string `toml:"display_name"`
		Location    string `toml:"location"`
		Gender      string `toml:"gender"`
		Sprites     struct {
			Neutral  []string `toml:"neutral"`
			Positive []string `toml:"positive"`
			Negative []string `toml:"negative"`
		} `toml:"sprites"`
	}
	if _, err := toml.DecodeFile(configPath, &config); err != nil {
		log.Panicf("failed to read character from path %s: %v", configPath, err)
	}

	folder := path.Dir(configPath)
	gifs := findFiles(folder, ".gif")
	character := &Character{
		Name:        config.DisplayName,
		Location:    config.Location,
		Blip:        findSound("blip" + config.Gender),
		Poses:       findPoses(path.Base(folder), gifs),
		Animations:  findAnimations(gifs),
		defaultPose: "normal",
		moods: map[Sentiment][]string{
			Neutral:  config.Sprites.Neutral,
			Positive: config.Sprites.Positive,
			Negative: config.Sprites.Negative,
		},
	}
	if character.Poses[character.defaultPose] == nil {
		if len(config.Sprites.Neutral) == 0 {
			log.Panicf("%s has to say a neutral pose, because there is none called %q", configPath, character.defaultPose)
		}
		character.defaultPose = config.Sprites.Neutral[0]
	}
	return character
})

// pose returns the pose with that name, or the usual one if it is empty.
func (c *Character) pose(name string) *Pose {
	if name == "" {
		name = c.defaultPose
	}
	return choose("pose of "+c.Name, c.Poses, name)
}

// poseFor returns one of the poses with which the character would say a text
// with that sentiment. It is always the same one for the same text.
func (c *Character) poseFor(sentiment Sentiment, text string) *Pose {
	names := c.moods[sentiment]
	if len(names) == 0 {
		return c.pose("")
	}
	hash := fnv.New32a()
	hash.Write([]byte(text))
	return c.pose(names[hash.Sum32()%uint32(len(names))])
}

func (c *Character) animation(name string) *Sprites {
	return loadSprites(choose("animation of "+c.Name, c.Animations, name))
}

// loops are the GIFs that are poses as well, despite not having "-talk" in
// their name. They are true if the character is talking, and false if they show
// something else that goes on in silence, such as laughing.
var loops = map[string]bool{
	"adrian-smiling":         true,
	"bikini-disappointed":    true,
	"bikini-laughing":        false,
	"bikini-smiling":         true,
	"desiree-happy":          true,
	"godot-handondesk":       true,
	"godot-handondesk-mug":   true,
	"godot-heh":              true,
	"godot-heh-mug":          true,
	"godot-pointing":         true,
	"godot-pointing-mug":     true,
	"godot-zoom":             true,
	"judge-thinking":         false,
	"judge_brother-thinking": false,
	"larry-sweating":         false,
	"maya-sniffle":           false,
	"ron-disappointed":       true,
	"will-smiling":           false,
}

// findPoses finds the poses of a character by the names of their GIFs:
//   - "maya-sad-talk" and "maya-sad-idle" are the pose "sad".
//   - "victor-side-talk-2" is the pose "side-2", another way to talk in "side".
//   - "max-toss1-in" goes before the pose "toss1".
func findPoses(character string, gifs map[string]string) map[string]*Pose {
	poses := make(map[string]*Pose)
	for gif, path := range gifs {
		name, variant, talks := strings.Cut(gif, "-talk")
		if moves, isLoop := loops[gif]; isLoop {
			talks = moves
		} else if !talks {
			continue
		}

		pose := &Pose{
			TalkGif: path,
			IdleGif: gifs[name+"-idle"],
			CloseUp: isCloseUp(name),
		}
		if pose.IdleGif == "" {
			pose.IdleGif = path
			pose.StillIdle = talks
		}
		if intro := name + "-in"; gifs[intro] != "" {
			pose.Intro = intro
		}
		poses[strings.TrimPrefix(name, character+"-")+variant] = pose
	}
	return poses
}

// isCloseUp tells whether the face of the character fills the screen in a GIF,
// by its name without "-talk".
func isCloseUp(name string) bool {
	return strings.HasSuffix(name, "-zoom")
}

func findAnimations(gifs map[string]string) map[string]string {
	animations := make(map[string]string)
	for gif, path := range gifs {
		if !strings.Contains(gif, "-talk") && !strings.HasSuffix(gif, "-idle") {
			animations[gif] = path
		}
	}
	return animations
}

// Cue is something that happens AtMs of an animation.
type Cue struct {
	AtMs  int
	Sound string
	Flash bool // the screen turns white
	Shake bool // the screen shakes
}

// cues are the ones of the animations that are not silent.
var cues = map[string][]Cue{
	"adrian-damage":        {{Sound: "stab2", Shake: true}, {AtMs: 770, Sound: "shattering"}},
	"armstrong-damage":     {{Sound: "damage2", Flash: true}},
	"atmey-damage":         {{AtMs: 50, Sound: "damage2", Flash: true, Shake: true}},
	"bikini-damage":        {{AtMs: 160, Sound: "stab2", Flash: true}},
	"edgeworth-damage":     {{AtMs: 100, Sound: "stab2", Flash: true, Shake: true}},
	"edgeworth-deskslam":   {{AtMs: 210, Sound: "deskslam"}},
	"franziska-damage":     {{AtMs: 25, Sound: "stab", Flash: true, Shake: true}},
	"franziska-whip":       {{AtMs: 690, Sound: "whip"}, {AtMs: 740, Sound: "whack", Flash: true}},
	"godot-catch":          {{Sound: "slidin-cofe"}},
	"godot-catch-steaming": {{Sound: "slidin-cofe"}},
	"godot-chugs":          {{Sound: "chug"}},
	"godot-damage":         {{Sound: "damage2", Flash: true, Shake: true}},
	"godot-deskslam":       {{AtMs: 250, Sound: "deskslam"}},
	"godot-deskslam-mug":   {{AtMs: 250, Sound: "gavel"}},
	"godot-objection-mug":  {{AtMs: 210, Sound: "guilty", Flash: true}},
	"godot-sips":           {{AtMs: 550, Sound: "chug"}},
	"karma-snap":           {{AtMs: 420, Sound: "fwasshing", Flash: true}},
	"killer-damage":        {{AtMs: 700, Sound: "loudbang"}, {AtMs: 2_160, Sound: "thud"}},
	"klavier-damage":       {{Sound: "damage2", Flash: true}},
	"klavier-guitar":       {{Sound: "guitar"}},
	"klavier-pounds-in":    {{AtMs: 210, Sound: "deskslam"}},
	"lotta-damage":         {{Sound: "stab", Flash: true}},
	"maggey-salutes":       {{AtMs: 420, Sound: "swoop"}},
	"max-toss1-in":         {{AtMs: 130, Sound: "maaagical2"}},
	"max-toss2-in":         {{AtMs: 130, Sound: "maaagical2"}},
	"maya-shock":           {{AtMs: 160, Sound: "stab", Flash: true}},
	"moe-damage":           {{AtMs: 25, Sound: "stab", Shake: true}},
	"oldbag-damage":        {{AtMs: 50, Sound: "stab2", Flash: true}},
	"payne-damage":         {{AtMs: 25, Sound: "stab2", Flash: true, Shake: true}},
	"phoenix-deskslam":     {{AtMs: 150, Sound: "deskslam"}},
	"phoenix-ohshit":       {{AtMs: 840, Sound: "stab2", Flash: true}},
	"redd-bragging":        {{AtMs: 430, Sound: "bling2"}},
	"redd-breaks":          {{AtMs: 2_460, Sound: "deskslam"}},
	"redd-damage":          {{Sound: "stab2", Flash: true}},
	"regina-sparkles-in":   {{AtMs: 150, Sound: "maaagical2"}},
}

const (
	soundsFolder       = "assets/sound"
	songsFolder        = "assets/music"
	exclamationsFolder = "assets/exclamations"
)

var (
	audioExtensions  = []string{".wav", ".mp3", ".ogg", ".m4a", ".flac"}
	bubbleExtensions = []string{".gif", ".png"}
)

// sounds are the sound effects of the program.
var sounds = sync.OnceValue(func() map[string]string {
	sounds := make(map[string]string)
	for name, path := range findFiles(soundsFolder, audioExtensions...) {
		sounds[strings.TrimPrefix(name, "sfx-")] = path
	}
	return sounds
})

// findSound returns the path of a sound effect of the program.
func findSound(name string) string {
	return choose("sound", sounds(), name)
}

// addOwn returns some files of the program along with the ones that a script
// has in its folder, which are used instead of any others with the same name.
func addOwn(files map[string]string, folder string, extensions []string) map[string]string {
	all := maps.Clone(files)
	if exists(folder) {
		maps.Copy(all, findFiles(folder, extensions...))
	}
	return all
}

// Place is a part of the courtroom.
type Place struct {
	Background string
	Bench      string // in front of whoever is there; may be empty
	BenchX     int
}

// findPlaces returns the places where a scene can happen, with the given style
// of benches.
func findPlaces(bench string) map[string]Place {
	benches := choose("bench", map[string]string{
		"aj": "assets/fg/aj_bench_",
		"pr": "assets/fg/pr_bench_",
	}, bench)
	return map[string]Place{
		"left":    {Background: "assets/bg/bg_left.png", Bench: benches + "left.png"},
		"center":  {Background: "assets/bg/bg_center.png", Bench: "assets/fg/witness_stand.png", BenchX: 32},
		"right":   {Background: "assets/bg/bg_right.png", Bench: benches + "right.png"},
		"judge":   {Background: "assets/bg/bg_judge.png"},
		"counsel": {Background: "assets/bg/bg_counsel.png"},
		"court":   {Background: "assets/bg/bg_court.png"},
	}
}
