## Installation

1. Install [FFmpeg](https://ffmpeg.org/download.html). It has to be in the `PATH`.
2. Download the file for your system and extract it.
3. Try one of the examples:

```sh
./gobjection examples/trial.json
```

The [README](https://github.com/MARCROCK22/gobjection#readme) explains how to write a script.

- Windows may warn that the program is not signed.
- macOS blocks it because it is not signed. To allow it, run this where you extracted it:
  `xattr -dr com.apple.quarantine gobjection-VERSION-macos-arm64`
- The file for macOS is for Apple silicon (M1 or later) and needs macOS 13 or later.
- On other computers, build it from the code as the README says.
