package doctor

import (
	"strings"
	"testing"

	"github.com/lumiocraft/voxpen/internal/audio"
)

func TestAllHealthy(t *testing.T) {
	env := Env{
		GOOS:        "linux",
		SessionType: "x11",
		AudioTools:  []audio.Tool{{Name: "arecord", Path: "/usr/bin/arecord"}},
		PasteTools:  map[string]bool{"xclip": true, "xdotool": true},
		WhisperBin:  "/usr/local/bin/whisper-cli",
		ModelPath:   "/home/u/.local/share/voxpen/models/ggml-tiny.en.bin",
	}
	out := Format(Run(env))
	if !strings.Contains(out, "All good") {
		t.Errorf("healthy env reported problems:\n%s", out)
	}
}

func TestWaylandMissingWtype(t *testing.T) {
	env := Env{
		GOOS:        "linux",
		SessionType: "wayland",
		AudioTools:  []audio.Tool{{Name: "sox", Path: "/usr/bin/sox"}},
		PasteTools:  map[string]bool{"wl-copy": true, "wtype": false, "ydotool": false},
		WhisperBin:  "/usr/bin/whisper-cli",
		ModelPath:   "/m.bin",
	}
	out := Format(Run(env))
	if !strings.Contains(out, "Wayland") || !strings.Contains(out, "wtype") {
		t.Errorf("wayland paste problem not diagnosed:\n%s", out)
	}
}

func TestMissingWhisper(t *testing.T) {
	env := Env{GOOS: "linux", SessionType: "x11",
		AudioTools: []audio.Tool{{Name: "sox", Path: "/usr/bin/sox"}},
		PasteTools: map[string]bool{"xclip": true, "xdotool": true}}
	checks := Run(env)
	var found bool
	for _, c := range checks {
		if c.Name == "whisper.cpp CLI" && !c.OK && strings.Contains(c.Fix, "cmake") {
			found = true
		}
	}
	if !found {
		t.Errorf("no whisper build guidance: %+v", checks)
	}
}

func TestMissingMicWindows(t *testing.T) {
	env := Env{GOOS: "windows", PasteTools: map[string]bool{"powershell": true},
		WhisperBin: "w", ModelPath: "m"}
	out := Format(Run(env))
	if !strings.Contains(out, "ffmpeg") {
		t.Errorf("windows mic fix missing:\n%s", out)
	}
}

func TestAnyFailed(t *testing.T) {
	if AnyFailed(nil) {
		t.Error("nil checks reported failed")
	}
	ok := []Check{{Name: "a", OK: true}}
	if AnyFailed(ok) {
		t.Error("all-ok reported failed")
	}
	bad := []Check{{Name: "a", OK: true}, {Name: "b", OK: false}}
	if !AnyFailed(bad) {
		t.Error("a failing check was not reported")
	}
}
