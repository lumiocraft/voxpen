# Changelog

## 1.0.0 - 2026-12-02

First release.

- Push-to-talk dictation: `voxpen daemon` listens on a Unix socket for
  `voxpen press` / `voxpen release` / `voxpen toggle`, so any desktop
  hotkey tool can drive it with no input hooks or accessibility daemons.
  `voxpen listen` gives the same loop in a plain terminal, and
  `voxpen transcribe <file.wav>` processes an existing recording.
- Offline transcription through whisper.cpp (separate CLI); the speech
  model downloads once, on first use or via `voxpen models pull`.
- Per-app style profiles (email, chat, code, raw) chosen from the
  focused window title, with ordered rules in config.
- Custom dictionary: `phrase = replacement` pairs that bias the whisper
  prompt and rewrite misses, longest match first, whole phrases only.
- Spoken punctuation ("comma", "question mark", "new paragraph", ...)
  with whole-word matching.
- Paste into the focused field via the platform's own tools
  (xclip/xdotool, wl-clipboard/wtype, pbcopy, PowerShell) with clipboard
  restore afterwards.
- `voxpen doctor` diagnoses microphone, whisper.cpp, model, paste and
  permission problems per OS with concrete fixes, including Wayland.
  Exits 1 when any check fails, for use in scripts.
- 6.4 MB stripped binary, ~2 ms startup, pure Go standard library,
  MIT licensed.
