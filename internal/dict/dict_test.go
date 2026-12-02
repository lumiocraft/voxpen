package dict

import (
	"path/filepath"
	"testing"
)

func TestParse(t *testing.T) {
	d := Parse("# comment\n\nvox pen = voxpen\n get hub = GitHub \nbad line no equals\n = empty\n")
	if len(d.Entries) != 2 {
		t.Fatalf("got %d entries, want 2: %+v", len(d.Entries), d.Entries)
	}
}

func TestLongestFirst(t *testing.T) {
	d := Parse("pen = pen2\nvox pen = voxpen")
	if d.Entries[0].Phrase != "vox pen" {
		t.Fatalf("longest phrase did not sort first: %+v", d.Entries)
	}
	got := d.Apply("sync the vox pen now")
	if got != "sync the voxpen now" {
		t.Errorf("got %q", got)
	}
}

func TestWholePhraseOnly(t *testing.T) {
	d := Parse("sam = Samir")
	if got := d.Apply("the sample stays"); got != "the sample stays" {
		t.Errorf("matched inside a word: %q", got)
	}
}

func TestReplacementSpellingWins(t *testing.T) {
	d := Parse("get hub = GitHub")
	if got := d.Apply("push to get hub"); got != "push to GitHub" {
		t.Errorf("got %q", got)
	}
}

func TestStartOfTextCapitalized(t *testing.T) {
	d := Parse("get hub = GitHub")
	// Already mixed-case replacement is untouched by the leading capital.
	if got := d.Apply("Get hub wins"); got != "GitHub wins" {
		t.Errorf("got %q", got)
	}
}

func TestCaseInsensitiveMatch(t *testing.T) {
	d := Parse("vox pen = voxpen")
	// Matching ignores case; the replacement keeps its own spelling,
	// with only a sentence-start capital mirrored from the match.
	if got := d.Apply("VOX PEN and Vox Pen"); got != "Voxpen and voxpen" {
		t.Errorf("got %q", got)
	}
}

func TestTerms(t *testing.T) {
	d := Parse("a = X\nb = X\nc = Y")
	terms := d.Terms()
	if len(terms) != 2 || terms[0] != "X" || terms[1] != "Y" {
		t.Errorf("got %v", terms)
	}
}

func TestLoadMissingFile(t *testing.T) {
	d, err := Load(filepath.Join(t.TempDir(), "nope.txt"))
	if err != nil || len(d.Entries) != 0 {
		t.Errorf("missing file: d=%v err=%v", d, err)
	}
}
