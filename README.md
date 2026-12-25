<div align="center">

<img src="assets/repo/gobjection.png" alt="Gobjection!" width="320">

# gobjection

Convierte un guion en JSON en un video al estilo de *Ace Attorney*, con personajes,
animaciones, música, efectos de sonido, pruebas y veredictos.

<img src="assets/repo/demo.gif" alt="Un juicio de ejemplo" width="512">

</div>

## Requisitos

- [Go](https://go.dev/dl/) 1.27.5 o superior.
- [FFmpeg](https://ffmpeg.org/download.html) con `libx264`, instalado y en el `PATH`.

## Uso

```sh
git clone https://github.com/MARCROCK22/gobjection
cd gobjection
go run . guion.json salida.mp4
```

Sin argumentos, lee `script.json` y crea `output.mp4`. Hay que ejecutarlo desde la carpeta
del proyecto, porque ahí busca la carpeta `assets`.

## Tu primer guion

Este es el guion del video de arriba. Guárdalo como `guion.json` en la carpeta del proyecto:

```json
{
  "data": [
    {"kind": "music", "content": "pwr/trial"},
    {"kind": "gavel", "times": 2},
    {"kind": "dialog", "character_name": "judge", "content": "¿Está lista la defensa?"},
    {"kind": "animation", "character_name": "phoenix", "animation_name": "phoenix-deskslam"},
    {
      "kind": "dialog",
      "character_name": "phoenix",
      "pose": "document",
      "content": "¡Este gopher es inocente!",
      "evidence": "assets/repo/gopher-phoenix.png"
    },
    {"kind": "exclamation", "content": "objection", "character_name": "edgeworth"},
    {
      "kind": "dialog",
      "character_name": "edgeworth",
      "pose": "pointing",
      "content": "¡Ese gopher no comprueba sus errores!"
    },
    {"kind": "music"},
    {"kind": "dialog", "character_name": "judge", "content": "Declaro al acusado..."},
    {"kind": "verdict", "content": "Culpable", "guilty": true}
  ]
}
```

## El guion

`data` es la lista de lo que pasa en el video, en orden. El `kind` de cada entrada decide
qué otros campos usa:

| `kind` | Qué hace | Campos |
|---|---|---|
| `dialog` | Un personaje dice `content` | `character_name`, `content`, `pose`, `name`, `evidence`, `location`, `pan` |
| `animation` | Un personaje hace una animación, con sus sonidos | `character_name`, `animation_name`, `location`, `pan` |
| `exclamation` | Un grito: `objection`, `holdit`, `takethat` o `ridiculous` | `content`, `character_name` (de quién es la voz) |
| `scene` | Muestra un lugar vacío durante dos segundos | `location` (por defecto, `court`) |
| `gavel` | El juez golpea con el mazo | `times` (por defecto, 1) |
| `verdict` | Las letras de `content` caen de una en una; mejor que sea corto | `content`, `guilty` |
| `testimony` | `content` parpadea en una esquina hasta el siguiente `testimony` | `content` (sin él, solo quita el anterior) |
| `music` | Repite una canción hasta el siguiente `music` | `content` (sin él, solo para la anterior) |
| `sound` | Reproduce un efecto a la vez que lo siguiente | `content` |

Los campos con más detalles:

- **`name`** es el nombre que sale sobre el texto, si no quieres el del personaje.
- **`pose`** depende de cada personaje. Si no la pones, usa la habitual.
- **`evidence`** es la ruta de una imagen, a partir de la carpeta del guion.
- **`location`** es `left`, `center`, `right`, `judge`, `counsel` (junto a la defensa) o
  `court` (la sala desde lejos). Si no lo pones, es el sitio habitual del personaje.
- **`pan`** desplaza la cámara hasta el personaje en lugar de cortar. Funciona entre `left`,
  `center` y `right`.
- **`guilty`** pone el veredicto en negro y más lento.

Junto a `data` puedes poner `"bench": "pr"` para usar las mesas de *Phoenix Wright* en lugar
de las de *Apollo Justice* (`"aj"`).

El texto se reparte solo en líneas y páginas. Además del alfabeto latino, admite griego,
cirílico, chino, japonés, coreano, árabe, hebreo y tailandés. Los emojis no se dibujan.

### Poses automáticas

Con `"auto_pose": true` junto a `data`, los diálogos sin `pose` usan una que pega con lo que se
dice: positiva, neutral o negativa. El mismo texto siempre recibe la misma pose.

Lo decide [un modelo multilingüe](https://huggingface.co/cardiffnlp/twitter-xlm-roberta-base-sentiment),
el mismo de [objection_engine](https://github.com/LuisMayo/objection_engine), que funciona en tu
ordenador y sin conexión. Es opcional y hay que descargarlo una vez, unos 380 MB como mucho:

```sh
go run . -download-model
```

Se guarda en `models/sentiment`; para quitarlo, borra esa carpeta. No entiende bien el
sarcasmo, así que pon tú la `pose` donde importe.

### Si algo está mal

El programa suele decir en qué línea del JSON o en qué entrada está el error. Si un nombre no
existe, muestra los que sí. Es la forma más rápida de ver las poses de un personaje:

```
unknown pose of Phoenix: "triste". It can be: coffee, confident, document, handsondesk, normal, pointing, sheepish, sweating, thinking, zoom
it happened in the entry 2 of the script, a "dialog"
```

## Qué hay disponible

<details>
<summary><b>Personajes de los juegos</b> (54)</summary>

`acro`, `adrian`, `angel`, `april`, `armstrong`, `atmey`, `bentrilo`, `bikini`, `cody`, `dahlia`,
`dee`, `desiree`, `edgeworth`, `ema`, `franziska`, `gant`, `godot`, `grossberg`, `gumshoe`,
`ini`, `jake`, `judge`, `judge_brother`, `karma`, `killer`, `klavier`, `lana`, `larry`, `lisa`,
`lotta`, `maggey`, `matt`, `max`, `maya`, `meekins`, `moe`, `morgan`, `oldbag`, `payne`, `pearl`,
`phoenix`, `polly`, `redd`, `regina`, `ron`, `sahwit`, `sal`, `terry`, `tigre`, `victor`,
`viola`, `wellington`, `will`, `yanni`

Las animaciones de cada uno son los GIF de `assets/characters/<personaje>` que no llevan
`-talk` ni terminan en `-idle`, como `phoenix-deskslam`.

</details>

<details>
<summary><b>Personajes propios</b> (2)</summary>

`chiko`, `claude`

No son de los juegos, así que están aparte, en `assets/custom_characters`. Se usan igual que los
demás.

</details>

<details>
<summary><b>Canciones</b></summary>

`cross-moderato`, `jfa/cross-moderato`, `jfa/objection`, `jfa/press`, `jfa/trial`, `pursuit`,
`pwr/cross-moderato`, `pwr/objection`, `pwr/press`, `pwr/trial`, `tat/cross-moderato`,
`tat/objection`, `tat/press`, `tat/trial`

</details>

<details>
<summary><b>Efectos de sonido</b></summary>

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
<summary><b>Voces de los gritos</b></summary>

- `holdit`: `apollo`, `edgeworth`, `mia`, `phoenix`
- `objection`: `apollo`, `edgeworth`, `godot`, `karma`, `klavier`, `kristoph`, `mia`, `payne`, `phoenix`
- `takethat`: `apollo`, `edgeworth`, `mia`, `phoenix`

Si el personaje no tiene voz para un grito, suena una genérica.

</details>

## Añadir un personaje

No hace falta tocar el código. Crea la carpeta `assets/custom_characters/<personaje>`, con un
nombre que no tenga otro personaje, y sus GIF de 256×192 con fondo transparente:

- `<personaje>-<pose>-talk.gif`, mientras habla.
- `<personaje>-<pose>-idle.gif`, cuando termina de hablar.
- `<personaje>-<animación>.gif`, para sus animaciones.

Y un `config.toml`:

```toml
display_name = "Gopher"
location = "center" # donde aparece si el guion no lo dice
gender = "male"     # sonido al hablar: "male" o "female"

[sprites]
neutral = ["normal"] # la primera es la habitual si no tiene una pose "normal"
positive = []        # estas dos solo las usa auto_pose
negative = []
```

## Desarrollo

```sh
go vet .
go test .
```

## Aviso

Es un proyecto de fans, sin relación con Capcom. *Ace Attorney*, sus personajes, su música y
sus voces pertenecen a Capcom.
