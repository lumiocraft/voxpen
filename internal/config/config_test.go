package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDefaultsComplete(t *testing.T) {
	c := Default()
	if c.Profile == "" || c.Model == "" || c.SampleRate != 16000 || len(c.AppProfiles) == 0 {
		t.Errorf("incomplete defaults: %+v", c)
	}
}

func TestLoadMissingIsDefault(t *testing.T) {
	c, err := Load(filepath.Join(t.TempDir(), "nope.json"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Profile != Default().Profile {
		t.Errorf("missing file changed defaults")
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "config.json")
	c := Default()
	c.Profile = "email"
	c.SignOff = "Best,\nA."
	if err := c.Save(path); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		// Windows has no Unix permission bits; the file lands 0666 there.
		info, _ := os.Stat(path)
		if info.Mode().Perm() != 0o600 {
			t.Errorf("config not private: %v", info.Mode())
		}
	}
	back, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if back.Profile != "email" || back.SignOff != "Best,\nA." {
		t.Errorf("round trip: %+v", back)
	}
}

func TestProfileForApp(t *testing.T) {
	c := Default()
	cases := map[string]string{
		"Re: weekly sync - Gmail":      "email",
		"INBOX - Outlook":              "email",
		"main.go - Visual Studio Code": "code",
		"#general - Slack":             "chat",
		"some random window":           c.Profile,
	}
	for title, want := range cases {
		if got := c.ProfileFor(title); got != want {
			t.Errorf("ProfileFor(%q) = %q, want %q", title, got, want)
		}
	}
}

func TestAppRulesOrdered(t *testing.T) {
	c := Default()
	c.AppProfiles = []AppRule{
		{Match: "mail", Profile: "code"}, // first match wins
		{Match: "gmail", Profile: "email"},
	}
	if got := c.ProfileFor("Gmail"); got != "code" {
		t.Errorf("order not respected: %q", got)
	}
}
