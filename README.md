# voxpen

Push-to-talk dictation that writes like you do. Hold a key, talk, let go:
the text lands in the focused field, restyled for the app you are in -
an email reads like an email, a chat message stays casual, a code
comment stays lowercase. Your custom dictionary fixes the words speech
models always get wrong. Everything runs offline through whisper.cpp.

One native binary, **6.4 MB**, **~2 ms startup**. No Electron, no
runtime, no installer. Dictation only - no modes to learn.

## The problem

Speech models hear words, not writing. A raw whisper.cpp transcript of a
quick voice note comes back with filler words, misheard product names
and run-together text:

![Raw whisper.cpp transcript of a real dictation](docs/1-input.png)

## What voxpen does with it

voxpen runs the same audio through whisper.cpp, but first biases the
model with your dictionary terms, then applies the style profile that
fits the focused app:

![voxpen transcribing with the email profile](docs/2-operation.png)

The difference, on a real dictation (10.3 s of audio, tiny.en model):

![Raw transcript vs delivered text](docs/3-result.png)

Fillers gone, "Vox PenBuild" recognized as `voxpen`, "Get Hub" as
`GitHub`, sentence case fixed, sign-off added. That text is typed into
the focused field - and then your previous clipboard contents are
restored, so dictation never clobbers what you had copied.

## Install

```sh
git clone https://github.com/lumiocraft/voxpen
cd voxpen
go build -trimpath -ldflags="-s -w" -o voxpen .
```

voxpen drives whisper.cpp as its speech engine (kept as a separate
binary, so voxpen stays tiny and each part updates on its own):

```sh
git clone https://github.com/ggml-org/whisper.cpp
cd whisper.cpp && cmake -B build && cmake --build build --target whisper-cli
# put build/bin/whisper-cli on your PATH
```

Then check your machine end to end:

```sh
voxpen doctor
```

`doctor` verifies microphone capture, the whisper.cpp CLI, the speech
model, and - per OS and per display server - the paste path, printing
the exact install command or permission fix for whatever is missing,
including the Wayland-specific cases (wl-clipboard, wtype, compositor
keybindings) that trip up other dictation tools. Doctor exits with
status 1 when any check fails, so setup scripts can gate on it
(`voxpen doctor || ./fix-my-machine.sh`).

The speech model (~75 MB, tiny.en) downloads itself on first use, or
explicitly with `voxpen models pull`. Larger models (`base.en`,
`small.en`) are a config key away.

## Use it

```sh
voxpen daemon      # run once, from your session autostart
```

Bind any key in your desktop's own shortcut settings to:

```sh
voxpen press       # key down: start recording
voxpen release     # key up: transcribe and type
```

Because the hotkey is just two commands, there are no input hooks, no
accessibility daemons, and it works the same on X11, Wayland, macOS and
Windows - whatever can run a command on a key event can drive voxpen.
No desktop? `voxpen listen` gives the same push-to-talk loop in a plain
terminal (Enter to start, Enter to stop), and `voxpen transcribe
note.wav` processes an existing recording.

## Style profiles

voxpen picks the profile from the focused window (configurable):

| profile | what it does |
| ------- | ------------ |
| email   | sentence case, fillers removed, optional sign-off |
| chat    | casual casing kept, fillers removed, no trailing period |
| code    | all lowercase, no trailing period |
| raw     | the transcript exactly as recognized |

Spoken punctuation works everywhere: say "comma", "period",
"question mark", "new line" or "new paragraph" and the real marks land.
Matching is whole-word, so "periodically" and "command" stay intact.

## Custom dictionary

`~/.config/voxpen/dictionary.txt`, one pair per line:

```
vox pen = voxpen
get hub = GitHub
sam = Samir
```

Entries do two jobs: they bias the whisper prompt so the model spells
your terms right in the first place, and they rewrite any misses that
slip through - longest match first, whole phrases only.

## Privacy

No logs, no history, no accounts, no analytics. Audio lives in a temp
WAV for the seconds it takes to transcribe and is never written anywhere
else. The only network call voxpen ever makes is downloading the speech
model, once.

## Config

`~/.config/voxpen/config.json` (all keys optional):

```json
{
  "profile": "chat",
  "model": "tiny.en",
  "app_profiles": [{"match": "gmail", "profile": "email"}],
  "sign_off": "Best,\nAhmed",
  "paste_restore_ms": 1500
}
```

## Development

```sh
go test ./...   # style engine, dictionary, WAV handling, PTT machine,
                # engine parsing, paste/restore, doctor - all offline
```

The demo audio in the screenshots above is real speech (TTS-generated
for reproducibility) transcribed by the real whisper.cpp tiny.en model
through voxpen itself.

## Changelog and security

See [CHANGELOG.md](CHANGELOG.md) for releases and
[SECURITY.md](SECURITY.md) for the privacy model and how to report a
vulnerability.

## License

MIT - see [LICENSE](LICENSE).

---

Made by Lumiocraft - https://github.com/lumiocraft
