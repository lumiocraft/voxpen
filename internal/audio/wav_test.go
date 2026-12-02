package audio

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

// sineWAV writes a real 440 Hz tone, the way tests get a valid PCM WAV
// without a microphone.
func sineWAV(t *testing.T, seconds float64, rate int) string {
	t.Helper()
	n := int(seconds * float64(rate))
	samples := make([]int16, n)
	for i := range samples {
		samples[i] = int16(12000 * math.Sin(2*math.Pi*440*float64(i)/float64(rate)))
	}
	path := filepath.Join(t.TempDir(), "tone.wav")
	if err := WriteWAV(path, samples, rate); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestWriteAndInspectRoundTrip(t *testing.T) {
	path := sineWAV(t, 0.5, 16000)
	info, err := InspectWAV(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Channels != 1 || info.SampleRate != 16000 || info.Bits != 16 {
		t.Errorf("bad header: %+v", info)
	}
	if info.Duration < 0.49 || info.Duration > 0.51 {
		t.Errorf("duration %v, want ~0.5", info.Duration)
	}
	if info.DataBytes != 16000 {
		t.Errorf("data bytes %d, want 16000", info.DataBytes)
	}
}

func TestInspectRejectsNonWAV(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.wav")
	os.WriteFile(path, []byte("definitely not audio"), 0o644)
	if _, err := InspectWAV(path); err == nil {
		t.Error("accepted a non-WAV file")
	}
}

func TestAvailableToolsShape(t *testing.T) {
	// Whatever the CI machine has, the shape must be sane.
	for _, tool := range AvailableTools() {
		if tool.Name == "" || tool.Path == "" {
			t.Errorf("bad tool entry: %+v", tool)
		}
	}
}
