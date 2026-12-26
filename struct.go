package main

// VideoOptions describes the script of a video: what happens, in order.
type VideoOptions struct {
	Data []Data `json:"data"`

	// Bench is the desk of the lawyers: "aj" (the default) or "pr", which are
	// the ones of Apollo Justice and Phoenix Wright.
	Bench string `json:"bench"`

	// AutoPose chooses the poses that are not said from the sentiment of what
	// the characters say. It needs a model that has to be downloaded.
	AutoPose bool `json:"auto_pose"`

	// AutoObjection adds shouts of "objection" before some of the dialogs that
	// say something negative, which also change the music. It needs the model too.
	AutoObjection bool `json:"auto_objection"`

	// Folder is the one of the script. It may have the folders "characters",
	// "music", "sounds" and "exclamations", with what only this script uses.
	Folder string `json:"-"`
}

// Data is one entry of the script. Kind decides which other fields are used:
//   - "dialog": CharacterName says Content, in some Pose and maybe showing some
//     Evidence. Content can have marks like the ones of Markdown: see parseStyles.
//   - "animation": CharacterName performs AnimationName, such as
//     "phoenix-deskslam".
//   - "exclamation": Content, such as "objection", is shouted with the voice of
//     CharacterName if there is one.
//   - "evidence": Evidence covers the last scene for a moment, as large as it
//     fits.
//   - "scene": an empty Location is shown for a moment.
//   - "gavel": the judge slams the gavel, as many Times as said.
//   - "verdict": the letters of Content, which should be few, are slammed over
//     the last scene.
//   - "testimony": Content blinks in a corner until the next "testimony", which
//     has no Content if it is only to remove it.
//   - "music": the song Content, such as "pwr/trial", is repeated until the next
//     "music", which has no Content if it is only to stop it.
//   - "sound": the sound effect Content, such as "gallery", is played along with
//     what comes next.
type Data struct {
	Kind          string `json:"kind"`
	Name          string `json:"name"` // shown over the text instead of the one of the character
	Content       string `json:"content"`
	CharacterName string `json:"character_name"`
	AnimationName string `json:"animation_name"`

	Pose     string `json:"pose"`     // such as "thinking"; each character has its own
	Evidence string `json:"evidence"` // path of an image, from the folder of the script
	Times    int    `json:"times"`    // 1 by default
	Guilty   bool   `json:"guilty"`   // verdicts are either white, or black and slower

	// Location is "left", "center", "right", "judge", "counsel" (next to a
	// lawyer) or "court" (from afar). By default, it is the usual one of the
	// character. If Pan is set, the camera moves there from the previous one
	// instead of cutting, which is possible between the first three.
	Location string `json:"location"`
	Pan      bool   `json:"pan"`
}
