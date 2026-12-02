// Package doctor diagnoses the things that make dictation tools fail in
// practice - no capture tool, no model, missing clipboard utilities,
// sandbox restrictions - and prints the exact fix for the OS it runs on.
package doctor

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/lumiocraft/voxpen/internal/audio"
	"github.com/lumiocraft/voxpen/internal/config"
	"github.com/lumiocraft/voxpen/internal/engine"
	"github.com/lumiocraft/voxpen/internal/paste"
)

// Check is one diagnostic line.
type Check struct {
	Name   string
	OK     bool
	Detail string // what was found
	Fix    string // how to fix it, when not OK
}

// Env abstracts the system for testing.
type Env struct {
	GOOS        string
	SessionType string // XDG_SESSION_TYPE value
	AudioTools  []audio.Tool
	PasteTools  map[string]bool
	WhisperBin  string
	ModelPath   string // resolved model file, "" if missing
}

// Collect inspects the real system.
func Collect(c config.Config, dataDir string) Env {
	bin := engine.FindBin(c.WhisperBin, dataDir)
	// Report only what is already on disk; doctor never downloads.
	model := ""
	m := c.Model
	if m == "" {
		m = "tiny.en"
	}
	if filepath.IsAbs(m) || strings.HasSuffix(m, ".bin") {
		if _, err := os.Stat(m); err == nil {
			model = m
		}
	} else if _, err := os.Stat(filepath.Join(dataDir, "models", "ggml-"+m+".bin")); err == nil {
		model = filepath.Join(dataDir, "models", "ggml-"+m+".bin")
	}
	return Env{
		GOOS:        runtime.GOOS,
		SessionType: os.Getenv("XDG_SESSION_TYPE"),
		AudioTools:  audio.AvailableTools(),
		PasteTools:  paste.Available(),
		WhisperBin:  bin,
		ModelPath:   model,
	}
}

// Run evaluates the environment into checks.
func Run(e Env) []Check {
	var out []Check

	out = append(out, checkMic(e))
	out = append(out, checkWhisper(e)...)
	out = append(out, checkPaste(e)...)
	out = append(out, checkPermissions(e)...)
	return out
}

func checkMic(e Env) Check {
	if len(e.AudioTools) > 0 {
		names := make([]string, len(e.AudioTools))
		for i, t := range e.AudioTools {
			names[i] = t.Name
		}
		return Check{Name: "microphone capture", OK: true, Detail: "via " + strings.Join(names, ", ")}
	}
	fix := map[string]string{
		"linux":   "install alsa-utils (Debian/Ubuntu: sudo apt install alsa-utils) or sox",
		"darwin":  "afrecord ships with macOS - if this fails, check Microphone permission in System Settings > Privacy & Security",
		"windows": "install ffmpeg (winget install ffmpeg) or use the WSL build",
	}[e.GOOS]
	return Check{Name: "microphone capture", OK: false, Detail: "no capture tool found", Fix: fix}
}

func checkWhisper(e Env) []Check {
	bin := Check{Name: "whisper.cpp CLI", OK: e.WhisperBin != "", Detail: e.WhisperBin}
	if !bin.OK {
		bin.Detail = "not found"
		bin.Fix = "build it: git clone https://github.com/ggml-org/whisper.cpp && cmake -B build && cmake --build build --target whisper-cli, then put whisper-cli on your PATH (or set whisper_bin in config.json)"
	}
	model := Check{Name: "speech model", OK: e.ModelPath != "", Detail: e.ModelPath}
	if !model.OK {
		model.Detail = "not downloaded yet"
		model.Fix = "run any dictation once and voxpen downloads it, or: voxpen models pull"
	}
	return []Check{bin, model}
}

func checkPaste(e Env) []Check {
	switch e.GOOS {
	case "darwin":
		ok := e.PasteTools["pbcopy"]
		c := Check{Name: "paste into focused field", OK: ok, Detail: "pbcopy/pbpaste + System Events"}
		if !ok {
			c.Detail = "pbcopy missing (unexpected on macOS)"
			c.Fix = "reinstall macOS command line tools: xcode-select --install"
		}
		return []Check{c}
	case "windows":
		ok := e.PasteTools["powershell"]
		c := Check{Name: "paste into focused field", OK: ok, Detail: "PowerShell Set-Clipboard + SendKeys"}
		if !ok {
			c.Detail = "powershell not on PATH"
			c.Fix = "enable Windows PowerShell or run voxpen from a standard terminal"
		}
		return []Check{c}
	default:
		if e.SessionType == "wayland" {
			ok := e.PasteTools["wl-copy"] && (e.PasteTools["wtype"] || e.PasteTools["ydotool"])
			c := Check{Name: "paste into focused field (Wayland)", OK: ok,
				Detail: fmt.Sprintf("wl-copy=%v wtype=%v ydotool=%v", e.PasteTools["wl-copy"], e.PasteTools["wtype"], e.PasteTools["ydotool"])}
			if !ok {
				c.Fix = "install wl-clipboard and wtype (Debian/Ubuntu: sudo apt install wl-clipboard wtype); on GNOME also check that your shortcut tool can run `voxpen press`/`voxpen release`"
			}
			return []Check{c}
		}
		ok := e.PasteTools["xclip"] && e.PasteTools["xdotool"]
		c := Check{Name: "paste into focused field (X11)", OK: ok,
			Detail: fmt.Sprintf("xclip=%v xdotool=%v", e.PasteTools["xclip"], e.PasteTools["xdotool"])}
		if !ok {
			c.Fix = "install xclip and xdotool (Debian/Ubuntu: sudo apt install xclip xdotool)"
		}
		return []Check{c}
	}
}

func checkPermissions(e Env) []Check {
	switch e.GOOS {
	case "darwin":
		return []Check{{
			Name: "permissions", OK: true,
			Detail: "macOS will prompt for Microphone and Accessibility (for paste) on first use - approve both for your terminal",
		}}
	case "linux":
		if e.SessionType == "wayland" {
			return []Check{{
				Name: "permissions", OK: true,
				Detail: "Wayland: global hotkeys need your compositor's shortcut settings - bind any key to `voxpen press` / `voxpen release`; no input-hooks needed",
			}}
		}
		return []Check{{
			Name: "permissions", OK: true,
			Detail: "no special permissions needed: recording uses your audio tool, hotkeys come from your desktop's own shortcut settings",
		}}
	default:
		return []Check{{
			Name: "permissions", OK: true,
			Detail: "no admin rights needed",
		}}
	}
}

// AnyFailed reports whether any check failed; main uses it for the
// exit code so `voxpen doctor` is usable in scripts and setup checks.
func AnyFailed(checks []Check) bool {
	for _, c := range checks {
		if !c.OK {
			return true
		}
	}
	return false
}

// Format renders checks for the terminal.
func Format(checks []Check) string {
	var b strings.Builder
	failed := 0
	for _, c := range checks {
		mark := "ok  "
		if !c.OK {
			mark = "FAIL"
			failed++
		}
		fmt.Fprintf(&b, "[%s] %s: %s\n", mark, c.Name, c.Detail)
		if !c.OK && c.Fix != "" {
			fmt.Fprintf(&b, "       fix: %s\n", c.Fix)
		}
	}
	if failed == 0 {
		b.WriteString("\nAll good. Press-to-talk is ready.\n")
	} else {
		fmt.Fprintf(&b, "\n%d problem(s) found.\n", failed)
	}
	return b.String()
}
