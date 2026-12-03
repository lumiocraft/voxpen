# Security policy

## Reporting a vulnerability

Open a private security advisory at https://github.com/lumiocraft/voxpen/security/advisories/new
with a description and a reproducer. Please do not open a public issue for
security reports. You can expect a first response within a few days.

## Scope and privacy model

voxpen is offline by design: the only network call it ever makes is
downloading the speech model from huggingface.co, once. If you ever
observe other network traffic from voxpen itself, treat it as a security
bug and report it.

Things to know:

- Dictated audio lives in a temporary WAV file for the seconds it takes
  to transcribe. voxpen keeps no logs and no history.
- The daemon's control socket (`$XDG_RUNTIME_DIR/voxpen.sock`) accepts
  commands from any process running as your user - the same trust level
  as any local hotkey tool.
- voxpen runs external tools for capture, transcription and paste
  (arecord/sox/ffmpeg, whisper-cli, xclip/xdotool/wl-clipboard/wtype,
  pbcopy, PowerShell). Their own security posture applies; `voxpen
  doctor` shows exactly which tools are in use.
- Config and dictionary files are written with owner-only permissions
  (0600).
