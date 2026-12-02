package engine

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseOutput(t *testing.T) {
	raw := `whisper_init_from_file_with_params_no_state: loading model
system_info: n_threads = 4
main: processing audio

 Hey Sam, thanks for the update.
 I will review it this afternoon.

whisper_print_timings: total time = 812 ms
`
	got := ParseOutput(raw)
	want := "Hey Sam, thanks for the update. I will review it this afternoon."
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPromptFromTerms(t *testing.T) {
	if got := Prompt(nil); got != "" {
		t.Errorf("empty terms gave prompt %q", got)
	}
	got := Prompt([]string{"voxpen", "GitHub"})
	want := "Vocabulary: voxpen, GitHub."
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestResolveModelAbsolutePath(t *testing.T) {
	f := filepath.Join(t.TempDir(), "custom.bin")
	os.WriteFile(f, []byte("fake"), 0o644)
	p, err := ResolveModel(f, t.TempDir(), nil)
	if err != nil || p != f {
		t.Errorf("p=%q err=%v", p, err)
	}
}

func TestResolveModelDownloadOnce(t *testing.T) {
	dir := t.TempDir()
	calls := 0
	dl := func(url, dest string) error {
		calls++
		if url != ModelURL("tiny.en") {
			t.Errorf("unexpected url %s", url)
		}
		return os.WriteFile(dest, []byte("model"), 0o644)
	}
	p1, err := ResolveModel("tiny.en", dir, dl)
	if err != nil {
		t.Fatal(err)
	}
	p2, err := ResolveModel("tiny.en", dir, dl)
	if err != nil {
		t.Fatal(err)
	}
	if p1 != p2 || calls != 1 {
		t.Errorf("downloaded %d times, want 1 (p1=%q p2=%q)", calls, p1, p2)
	}
}

func TestResolveModelMissingAbsolute(t *testing.T) {
	if _, err := ResolveModel("/no/such/model.bin", t.TempDir(), nil); err == nil {
		t.Error("missing absolute model accepted")
	}
}

func TestFindBinOverride(t *testing.T) {
	if got := FindBin("/opt/whisper-cli", t.TempDir()); got != "/opt/whisper-cli" {
		t.Errorf("override lost: %q", got)
	}
}
