package style

import (
	"strings"
	"testing"
)

func TestSpokenPunctuation(t *testing.T) {
	cases := []struct{ in, want string }{
		{"thanks for the update period", "thanks for the update."},
		{"hey Sam comma thanks period", "hey Sam, thanks."},
		{"did it ship question mark", "did it ship?"},
		{"great exclamation mark", "great!"},
		{"first line new line second line", "first line\nsecond line"},
		{"one new paragraph two", "one\n\ntwo"},
		{"use the api colon get", "use the api: get"},
		{"a semicolon b", "a; b"},
		{"periodically check", "periodically check"},   // no word-boundary match inside words
		{"the command palette", "the command palette"}, // no match inside a longer word
	}
	for _, c := range cases {
		got := ApplySpokenPunct(c.in)
		if got != c.want {
			t.Errorf("ApplySpokenPunct(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestEmailProfile(t *testing.T) {
	p := Profiles["email"]
	got := p.Rewrite("um hey sam comma the build is green period i will merge it this afternoon period", nil)
	want := "Hey sam, the build is green. I will merge it this afternoon."
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEmailSignOff(t *testing.T) {
	p := Profiles["email"]
	p.SignOff = "Best,\nAhmed"
	got := p.Rewrite("sounds good period", nil)
	if !strings.HasSuffix(got, "\n\nBest,\nAhmed") {
		t.Errorf("sign-off missing: %q", got)
	}
}

func TestCodeProfile(t *testing.T) {
	p := Profiles["code"]
	got := p.Rewrite("Fix the Retry Logic in the Auth Handler period", nil)
	want := "fix the retry logic in the auth handler"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestChatProfile(t *testing.T) {
	p := Profiles["chat"]
	got := p.Rewrite("uh on my way period", nil)
	want := "on my way" // chat stays casual: no forced capitalization
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRawProfileUntouched(t *testing.T) {
	p := Profiles["raw"]
	in := "um i Think This stays as Is"
	if got := p.Rewrite(in, nil); got != in {
		t.Errorf("raw profile changed text: %q -> %q", in, got)
	}
}

func TestFillersOnlyWholeWords(t *testing.T) {
	p := Profiles["email"]
	got := p.Rewrite("the aluminum summary period", nil)
	// "um" inside "aluminum" and "summary" must survive
	if !strings.Contains(got, "aluminum") || !strings.Contains(got, "summary") {
		t.Errorf("filler removal ate real words: %q", got)
	}
}

func TestFillerLeavesNoStrayComma(t *testing.T) {
	// A real whisper transcript starts "Um, hey Sam, ..." - dropping the
	// filler must not leave ", hey Sam".
	p := Profiles["email"]
	got := p.Rewrite("um, hey sam, thanks period", nil)
	if strings.HasPrefix(got, ",") || strings.HasPrefix(got, ".") {
		t.Errorf("stray leading punctuation: %q", got)
	}
	if got != "Hey sam, thanks." {
		t.Errorf("got %q", got)
	}
}

func TestCustomFillers(t *testing.T) {
	p := Profiles["email"]
	p.Fillers = []string{"basically"}
	got := p.Rewrite("basically it works period", nil)
	if strings.Contains(got, "basically") {
		t.Errorf("custom filler survived: %q", got)
	}
}

func TestDictionaryHookRuns(t *testing.T) {
	p := Profiles["email"]
	got := p.Rewrite("sync the vox pen repo period", func(s string) string {
		return strings.ReplaceAll(s, "vox pen", "voxpen")
	})
	if !strings.Contains(got, "voxpen repo") {
		t.Errorf("dictionary hook not applied: %q", got)
	}
}

func TestPronounI(t *testing.T) {
	p := Profiles["email"]
	got := p.Rewrite("i think i agree period", nil)
	if got != "I think I agree." {
		t.Errorf("got %q", got)
	}
}

func TestCapitalizeAfterNewline(t *testing.T) {
	p := Profiles["email"]
	got := p.Rewrite("first point period new line second point period", nil)
	if !strings.Contains(got, "\nSecond point.") {
		t.Errorf("no capitalization after newline: %q", got)
	}
}

func TestEmptyInput(t *testing.T) {
	for name, p := range Profiles {
		if got := p.Rewrite("", nil); got != "" {
			t.Errorf("%s: empty input gave %q", name, got)
		}
	}
}
