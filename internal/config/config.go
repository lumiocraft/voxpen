// Package config loads voxpen's JSON config: profile choice, per-app
// profile mapping, paths to the model and dictionary, and recorder
// settings. Everything has a working default; an empty config file is a
// complete config.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Config is the on-disk configuration.
type Config struct {
	// Profile is the default style profile: email, chat, code or raw.
	Profile string `json:"profile"`
	// AppProfiles maps a substring of the focused window's title or app
	// name (lowercase) to a profile, checked in order. First hit wins.
	AppProfiles []AppRule `json:"app_profiles"`
	// Model is the whisper.cpp model name (tiny.en, base.en, ...) or an
	// absolute path to a .bin file.
	Model string `json:"model"`
	// WhisperBin overrides the whisper.cpp CLI path. Empty = auto-detect.
	WhisperBin string `json:"whisper_bin"`
	// Dictionary is the path to the custom dictionary file.
	Dictionary string `json:"dictionary"`
	// SignOff, when set, is appended to email-profile dictation.
	SignOff string `json:"sign_off"`
	// SampleRate for recording. whisper.cpp wants 16 kHz.
	SampleRate int `json:"sample_rate"`
	// PasteRestoreMS is how long to wait before restoring the previous
	// clipboard contents after a paste.
	PasteRestoreMS int `json:"paste_restore_ms"`
}

// AppRule maps a window-title substring to a style profile.
type AppRule struct {
	Match   string `json:"match"`
	Profile string `json:"profile"`
}

// Default returns the out-of-the-box configuration.
func Default() Config {
	return Config{
		Profile: "chat",
		Model:   "tiny.en",
		AppProfiles: []AppRule{
			{Match: "mail", Profile: "email"},
			{Match: "gmail", Profile: "email"},
			{Match: "outlook", Profile: "email"},
			{Match: "thunderbird", Profile: "email"},
			{Match: "code", Profile: "code"},
			{Match: "neovim", Profile: "code"},
			{Match: "terminal", Profile: "code"},
			{Match: "slack", Profile: "chat"},
			{Match: "discord", Profile: "chat"},
			{Match: "telegram", Profile: "chat"},
		},
		SampleRate:     16000,
		PasteRestoreMS: 1500,
	}
}

// Dir is the per-user config directory.
func Dir() string {
	if d, err := os.UserConfigDir(); err == nil {
		return filepath.Join(d, "voxpen")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "voxpen")
}

// DataDir is where models and helper binaries live.
func DataDir() string {
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return filepath.Join(d, "voxpen")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "voxpen")
}

// Path is the config file location.
func Path() string { return filepath.Join(Dir(), "config.json") }

// Load reads the config, layering it over the defaults. A missing file
// is not an error.
func Load(path string) (Config, error) {
	c := Default()
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return c, err
	}
	if c.SampleRate == 0 {
		c.SampleRate = 16000
	}
	if c.PasteRestoreMS == 0 {
		c.PasteRestoreMS = 1500
	}
	return c, nil
}

// Save writes the config, creating the directory.
func (c Config) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o600)
}

// ProfileFor picks the profile for a focused-window title using the
// ordered app rules, falling back to the default profile.
func (c Config) ProfileFor(windowTitle string) string {
	wt := strings.ToLower(windowTitle)
	for _, r := range c.AppProfiles {
		if r.Match != "" && strings.Contains(wt, strings.ToLower(r.Match)) {
			return r.Profile
		}
	}
	return c.Profile
}
