<div align="center">

<img src="assets/repo/gobjection.png" alt="Gobjection!" width="320">

# gobjection

Turns a JSON script into a video in the style of *Ace Attorney*, with characters, animations,
music, sound effects, evidence and verdicts.

<img src="assets/repo/demo.gif" alt="An example trial" width="512">

</div>

## Installation

1. Install [FFmpeg](https://ffmpeg.org/download.html) with `libx264`. It has to be in the `PATH`.
2. Download the [latest release](https://github.com/MARCROCK22/gobjection/releases/latest) for
   Windows, Linux or macOS (Apple silicon) and extract it.
3. On macOS, which blocks the programs that are not signed, run this in the extracted folder:
   `xattr -d com.apple.quarantine gobjection`

On other systems, or to change the code, build it with [Go](https://go.dev/dl/) 1.27.5 or later:

```sh
git clone https://github.com/MARCROCK22/gobjection
cd gobjection
go build
```

## Usage

```sh
./gobjection script.json output.mp4
```

The output is `output.mp4` by default. The program can be run from any folder, but it has to stay
next to the `assets` folder.

To see the poses and the animations of a character:

```sh
./gobjection -show phoenix
```

It lists them and creates `phoenix-poses.png`, with a picture of each one and its name.

## Your first script

This is the script of the video above. Save it as `script.json` next to the program:

```json
{
  "data": [
    {"kind": "music", "content": "pwr/trial"},
    {"kind": "gavel", "times": 2},
    {"kind": "dialog", "character_name": "judge", "content": "Is the defense ready?"},
    {"kind": "animation", "character_name": "phoenix", "animation_name": "phoenix-deskslam"},
    {
      "kind": "dialog",
      "character_name": "phoenix",
      "pose": "document",
      "content": "This gopher is innocent!",
      "evidence": "assets/repo/gopher-phoenix.png"
    },
    {"kind": "exclamation", "content": "objection", "character_name": "edgeworth"},
    {
      "kind": "dialog",
      "character_name": "edgeworth",
      "pose": "pointing",
      "content": "That gopher doesn't check its errors!"
    },
    {"kind": "music"},
    {"kind": "dialog", "character_name": "judge", "content": "This court finds the defendant..."},
    {"kind": "verdict", "content": "Guilty", "guilty": true}
  ]
}
```

## Examples

The folder `examples` has a script for each thing that a video can have:

```sh
./gobjection examples/trial.json
```

| Example | What it shows |
|---|---|
| [`basic`](examples/basic.json) | Only dialogs: no poses, animations, music or sound effects |
| [`poses`](examples/poses.json) | Poses chosen by hand |
| [`auto_pose`](examples/auto_pose.json) | The same dialogs, with the poses [chosen by the model](#automatic-poses) |
| [`auto_objection`](examples/auto_objection.json) | Shouts and a change of music that are [not in the script](#automatic-objections) |
| [`text_effects`](examples/text_effects.json) | [Bold, italics, quotes, colors and text that moves](#text-effects) |
| [`animations`](examples/animations.json) | Animations with sounds, flashes and shakes |
| [`exclamations`](examples/exclamations.json) | Shouts, also in Spanish, with the voices of the characters and with the generic one |
| [`music`](examples/music.json) | Starting, changing and stopping the music |
| [`sounds`](examples/sounds.json) | Sound effects, one by one and at once |
| [`evidence`](examples/evidence.json) | Images next to whoever is talking, and one that covers the whole scene |
| [`testimony`](examples/testimony.json) | The sign that blinks in the corner |
| [`verdicts`](examples/verdicts.json) | White and black verdicts |
| [`camera`](examples/camera.json) | Places, camera movements and the other benches |
| [`languages`](examples/languages.json) | Eleven languages, with the name of the speaker changed |
| [`custom_characters`](examples/custom_characters.json) | Characters that are not from the games |
| [`own_files`](examples/own_files) | A script with [its own music, sounds and shouts](#using-your-own-music-sounds-and-shouts) |
| [`trial`](examples/trial.json) | A whole trial with almost everything above |

## The script

`data` is the list of what happens in the video, in order. The `kind` of each entry decides
which other fields it uses:

| `kind` | What it does | Fields |
|---|---|---|
| `dialog` | A character says `content` | `character_name`, `content`, `pose`, `name`, `evidence`, `location`, `pan` |
| `animation` | A character does an animation, with its sounds | `character_name`, `animation_name`, `location`, `pan` |
| `exclamation` | A [shout](#what-is-available), such as `objection` | `content`, `character_name` (whose voice it is) |
| `evidence` | Shows an image as large as it fits, for two and a half seconds | `evidence` |
| `scene` | Shows an empty place for two seconds | `location` (`court` by default) |
| `gavel` | The judge bangs the gavel | `times` (1 by default) |
| `verdict` | The letters of `content` slam in one by one, or word by word if it is not `guilty`; keep it short | `content`, `guilty` |
| `testimony` | `content` blinks in a corner until the next `testimony` | `content` (without it, it only removes the previous one) |
| `music` | Loops a song until the next `music` | `content` (without it, it only stops the previous one) |
| `sound` | Plays a sound effect along with what comes next | `content` |

More about some of the fields:

- **`name`** is the name shown above the text, if you don't want the one of the character.
- **`pose`** and **`animation_name`** depend on the character: [see which ones they have](#usage).
  Without a `pose`, they use their usual one.
- **`evidence`** is the path of an image, relative to the folder of the script. It is shrunk to fit
  in 64×64 pixels (the whole scene is 256×192), so crop it to what matters and make sure that any
  text is short and large. To show it larger, put an entry of the kind `evidence` before the `dialog`.
- **`location`** is `left`, `center`, `right`, `judge`, `counsel` (next to the defense) or
  `court` (the courtroom from afar). By default, it is the usual place of the character.
- **`pan`** moves the camera to the character instead of cutting. It works between `left`,
  `center` and `right`.
- **`guilty`** makes the verdict black and slower.

Next to `data` you can set `"bench": "pr"` to use the benches of *Phoenix Wright* instead of the
ones of *Apollo Justice* (`"aj"`).

The text is split into lines and pages automatically. It can be in any language: Latin, Cyrillic,
Chinese, Japanese, Korean, Arabic, Hebrew, Hindi, Thai... Emojis are not drawn.

### Text effects

The `content` of a `dialog` can have these marks:

| Mark | What it does |
|---|---|
| `*text*` | Italics |
| `**text**` | Bold |
| `~text~` | The letters go up and down, like a wave |
| `^text^` | The letters tremble |
| `==text==` | Orange, for what is important |
| `> text` | The whole line is a quote: it is blue and between quotation marks |

- They can be mixed: `~**text**~`.
- They have to be right next to the text, so `2 * 3 * 4` is left as it is.
- To write one of these symbols when it would be taken as a mark, put `\` before it. In JSON it is
  written twice: `"\\*text\\*"`.

### Automatic poses

With `"auto_pose": true` next to `data`, the dialogs without a `pose` use one that suits what
they say: positive, neutral or negative. The same text always gets the same pose.

This is decided by [a multilingual model](https://huggingface.co/cardiffnlp/twitter-xlm-roberta-base-sentiment),
the same one as [objection_engine](https://github.com/LuisMayo/objection_engine), which runs on
your computer without a connection. It is optional and has to be downloaded once, 380 MB at most:

```sh
./gobjection -download-model
```

It is saved in `models/sentiment`, next to `assets`; delete that folder to remove it. It is not good at sarcasm, so
set the `pose` yourself where it matters.

### Automatic objections

With `"auto_objection": true` next to `data`, "Objection!" is shouted before some dialogs, with the
voice of who says them. It needs the same model as the [automatic poses](#automatic-poses), and both
can be used at once.

- It happens when somebody answers something negative to somebody else. The judge never does it.
- There are at least two dialogs before the first one and between two of them. The shouts of the
  script count too.
- If the calm music of a game is playing (`trial` or `cross-moderato`), it stops, and the `objection`
  of the same game starts after the shout. Any other music goes on.

### If something is wrong

The program usually tells you which line of the JSON or which entry has the error. If a name does
not exist, it lists the ones that do:

```
unknown pose of Phoenix: "sad". It can be: coffee, confident, document, handsondesk, normal, pointing, sheepish, sweating, thinking, zoom
it happened in the entry 2 of the script, a "dialog"
```

## What is available

<details>
<summary><b>Characters of the games</b> (54)</summary>

`acro`, `adrian`, `angel`, `april`, `armstrong`, `atmey`, `bentrilo`, `bikini`, `cody`, `dahlia`,
`dee`, `desiree`, `edgeworth`, `ema`, `franziska`, `gant`, `godot`, `grossberg`, `gumshoe`,
`ini`, `jake`, `judge`, `judge_brother`, `karma`, `killer`, `klavier`, `lana`, `larry`, `lisa`,
`lotta`, `maggey`, `matt`, `max`, `maya`, `meekins`, `moe`, `morgan`, `oldbag`, `payne`, `pearl`,
`phoenix`, `polly`, `redd`, `regina`, `ron`, `sahwit`, `sal`, `terry`, `tigre`, `victor`,
`viola`, `wellington`, `will`, `yanni`

Use `-show` to [see their poses and their animations](#usage). An animation usually lasts between
half a second and two seconds.

</details>

<details>
<summary><b>Custom characters</b> (2)</summary>

`chiko`, `claude`

They are not from the games, so they are kept apart, in `assets/custom_characters`. They are used
like the others.

</details>

<details>
<summary><b>Songs</b></summary>

`cross-moderato`, `jfa/cross-moderato`, `jfa/objection`, `jfa/press`, `jfa/trial`, `pursuit`,
`pwr/cross-moderato`, `pwr/objection`, `pwr/press`, `pwr/trial`, `tat/cross-moderato`,
`tat/objection`, `tat/press`, `tat/trial`

</details>

<details>
<summary><b>Sound effects</b></summary>

`badum`, `bang`, `bip`, `bip2`, `bip3`, `bleep`, `bling2`, `blink`, `blipfemale`, `blipmale`,
`bvvt`, `cancel`, `chug`, `crowdgoeswhile`, `damage1`, `damage2`, `deskslam`, `dink`, `dogbark`,
`dooropens`, `dramapound`, `evidenceshoop`, `explosion`, `fwashing`, `fwasshing`, `gallery`,
`gallerycheer`, `gavel`, `grinding`, `grinding2`, `guilty`, `guitar`, `gunshot`, `gunshot2`,
`gunshot3`, `gunshot4`, `happyping`, `lightbang`, `lightbulb`, `lock`, `locksbreak`, `longwoosh`,
`loudbang`, `maaagical`, `maaagical2`, `maaagical3`, `meow`, `objection`, `objection-generic`,
`pageturn`, `peep`, `peep2`, `phone1`, `phone2`, `phone3`, `phone4`, `phone5`, `phonebeep`,
`photosnap`, `pichoop`, `powder`, `psyche1`, `realization`, `roar`, `saveblip`, `scenechange`,
`scroll`, `selectblip`, `selectblip2`, `selectjingle`, `shattering`, `shock`, `shock2`, `shook`,
`shook2`, `shoomp`, `shooop`, `sirens`, `slidin-cofe`, `smack`, `spritz`, `stab`, `stab2`,
`supershock`, `swing`, `swoop`, `swoop2`, `tap`, `tap2`, `tap3`, `testimony`, `testimony2`,
`thud`, `thud2`, `thud3`, `thud4`, `thump`, `thump2`, `thump3`, `thwap`, `tong`, `typwriter`,
`weakgunshot`, `whack`, `wham`, `whimper`, `whip`, `whoops`, `wipe`, `yip`, `zooma`

</details>

<details>
<summary><b>Shouts</b></summary>

- In English: `objection`, `holdit`, `takethat`, `ridiculous`
- In Spanish: `protesto`, `unmomento`, `tomaya`

These are the characters with their own voice:

- `holdit`: `apollo`, `edgeworth`, `mia`, `phoenix`
- `objection`: `apollo`, `edgeworth`, `godot`, `karma`, `klavier`, `kristoph`, `mia`, `payne`, `phoenix`
- `takethat`: `apollo`, `edgeworth`, `mia`, `phoenix`

For the others, there is a generic sound without words.

</details>

## Using your own music, sounds and shouts

Put them in these folders, next to your script. There is no need to create the ones that you don't
use:

| Folder | What to put in it | How to use it |
|---|---|---|
| `music` | `my-song.mp3` | `{"kind": "music", "content": "my-song"}` |
| `sounds` | `laugh.wav` | `{"kind": "sound", "content": "laugh"}` |
| `exclamations` | `eureka.gif` or `eureka.png` | `{"kind": "exclamation", "content": "eureka"}` |

- The sounds can be `.mp3`, `.wav`, `.ogg`, `.m4a` or `.flac`.
- A shout lasts 1.3 seconds. Its GIF has to be 256×192, with a transparent background. A PNG can
  have any size, and it shakes when it appears.
- The voice of a shout goes next to it: `eureka.wav` is the one of everybody, and
  `eureka-phoenix.wav` is only the one of `phoenix`. You can also add voices to the shouts of the
  program, such as `objection-maya.wav`.
- If the program already has something with the same name, yours is used.

Only the scripts of that folder can use them.

## Adding a character

There is no need to touch the code. Create the folder `characters/<character>` next to your script,
with a name that no other character has, and put in it 256×192 GIFs with a transparent background:

- `<character>-<pose>-talk.gif`, while they talk.
- `<character>-<pose>-idle.gif`, when they finish talking.
- `<character>-<animation>.gif`, for their animations.

And a `config.toml`:

```toml
display_name = "Gopher"
location = "center" # where they appear if the script doesn't say it
gender = "male"     # sound when talking: "male" or "female"

[sprites]
neutral = ["normal"] # the first one is the usual one if there is no "normal" pose
positive = []        # only auto_pose uses these two
negative = []
```

To check how it looks, give its folder to `-show`: `./gobjection -show characters/<character>`.

Only the scripts of that folder can use it. If you want to use it in any script, put it in
`assets/custom_characters` instead.

## Development

```sh
go vet .
go test .
```

GitHub publishes a release when a tag is pushed, if the tests pass:

```sh
git tag v1.1.0
git push origin v1.1.0
```

## License

The code is under the [MIT license](LICENSE), which does not cover the assets:

- This is a non-commercial fan project, not affiliated with Capcom. *Ace Attorney*, its characters,
  its music and its voices belong to Capcom.
- Each font has its own license next to it. The one for the Cyrillic alphabet can't be used
  commercially.
- The Go gopher was designed by [Renée French](https://reneefrench.blogspot.com/) and is under the
  [CC BY 4.0 license](https://creativecommons.org/licenses/by/4.0/). Here it wears a suit.
