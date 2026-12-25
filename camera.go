package main

import "image"

const (
	panMs = 500

	// Behind the close-ups there are lines that move this fast, and that look
	// the same after advancing linesPeriod.
	linesSpeed  = 480 // pixels per second
	linesPeriod = 256
)

// Camera is what was last on screen.
type Camera struct {
	shot  Shot
	scene Scene // of the shot, without what goes in front of it

	seated map[string]image.Image // whoever was last in each location
}

func NewCamera() Camera {
	return Camera{seated: make(map[string]image.Image)}
}

// Shot is what the camera looks at.
type Shot struct {
	Location string
	Pose     *Pose // of whoever is there; nil if they do not stay in any
}

func (s Shot) isCloseUp() bool {
	return s.Pose != nil && s.Pose.CloseUp
}

// shoot points the camera to a shot and returns the scene, which shows sprite
// unless it is nil.
func (v *Video) shoot(shot Shot, sprite image.Image, elapsedMs float64) Scene {
	place := choose("location", v.places, shot.Location)
	var scene Scene
	if shot.isCloseUp() {
		scene.add(loadImage("assets/bg/bg_action.png"), linesX(shot.Location, elapsedMs), 0)
	} else {
		scene.add(loadImage(place.Background), 0, 0)
	}
	if sprite != nil {
		scene.add(sprite, 0, 0)
	}
	if place.Bench != "" && !shot.isCloseUp() {
		scene.add(loadImage(place.Bench), place.BenchX, 0)
	}

	v.camera.shot = shot
	v.camera.scene = scene
	if !shot.isCloseUp() {
		v.camera.seated[shot.Location] = sprite
	}
	return scene
}

// linesX returns where the lines behind a close-up are. They go towards the
// back of the character, who looks to the other side of the courtroom.
func linesX(location string, elapsedMs float64) int {
	advanced := int(elapsedMs*linesSpeed/1_000) % linesPeriod
	if location == "right" {
		return advanced - linesPeriod
	}
	return -advanced
}

// lastScene returns the last scene without what was in front of it, which is
// the whole courtroom if there was none.
func (v *Video) lastScene() Scene {
	if v.camera.scene == (Scene{}) {
		return v.shoot(Shot{Location: "court"}, nil, 0)
	}
	return v.camera.scene
}

// The camera can pan between these locations, from left to right. The
// background and the foreground are at different distances, so to center each
// location they have to move differently.
var panorama = []struct {
	location                 string
	backgroundX, foregroundX float64
}{
	{"left", 0, 0},
	{"center", 520, 379},
	{"right", 1_040, 758},
}

// pan moves the camera from the last shot to another one, where the first
// sprite is waiting. It does nothing if it is not possible.
func (v *Video) pan(to Shot, waiting *Sprites) {
	from, target := -1, -1
	for i, seat := range panorama {
		if seat.location == v.camera.shot.Location {
			from = i
		}
		if seat.location == to.Location {
			target = i
		}
	}
	if from == -1 || target == -1 || from == target || v.camera.shot.isCloseUp() || to.isCloseUp() {
		return
	}

	v.camera.seated[to.Location] = waiting.images[0]
	for elapsedMs := range framesIn(panMs) {
		progress := elapsedMs / panMs
		progress = progress * progress * (3 - 2*progress) // starts and stops smoothly
		between := func(from, to float64) int {
			return int(from + (to-from)*progress)
		}
		backgroundX := between(panorama[from].backgroundX, panorama[target].backgroundX)
		foregroundX := between(panorama[from].foregroundX, panorama[target].foregroundX)

		var scene Scene
		scene.add(loadImage("assets/bg/bg_main.png"), -backgroundX, 0)
		for _, seat := range panorama {
			x := int(seat.foregroundX) - foregroundX
			place := v.places[seat.location]
			if sprite := v.camera.seated[seat.location]; sprite != nil {
				scene.add(sprite, x, 0)
			}
			scene.add(loadImage(place.Bench), x+place.BenchX, 0)
		}
		v.frames = append(v.frames, Frame{Scene: scene})
	}
}
