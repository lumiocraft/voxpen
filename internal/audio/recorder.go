package audio

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"
)

// Recorder captures microphone audio to a WAV file. It wraps the
// capture tool the platform already ships or commonly has, so the
// voxpen binary itself stays tiny and dependency-free.
type Recorder struct {
	tool string
	args func(outPath string, sampleRate int) []string

	mu     sync.Mutex
	cmd    *exec.Cmd
	cancel context.CancelFunc
	path   string
}

// Tool describes an available capture backend for diagnostics.
type Tool struct {
	Name string
	Path string
}

// candidate builds the argument list for one capture tool.
type candidate struct {
	name string
	args func(outPath string, sampleRate int) []string
}

func candidates() []candidate {
	return []candidate{
		{"arecord", func(out string, rate int) []string {
			return []string{"-q", "-f", "S16_LE", "-c", "1", "-r", fmt.Sprint(rate), "-t", "wav", out}
		}},
		{"sox", func(out string, rate int) []string {
			return []string{"-q", "-d", "-c", "1", "-r", fmt.Sprint(rate), "-b", "16", out}
		}},
		{"rec", func(out string, rate int) []string { // sox alias on some systems
			return []string{"-q", "-c", "1", "-r", fmt.Sprint(rate), "-b", "16", out}
		}},
		{"ffmpeg", func(out string, rate int) []string {
			src := "pulse"
			if runtime.GOOS == "darwin" {
				src = "avfoundation"
			}
			dev := "default"
			if runtime.GOOS == "darwin" {
				dev = ":0"
			}
			return []string{"-y", "-loglevel", "error", "-f", src, "-i", dev,
				"-ac", "1", "-ar", fmt.Sprint(rate), out}
		}},
		{"afrecord", func(out string, rate int) []string { // macOS builtin
			return []string{"-f", "WAVE", "-d", "LEI16", "-r", fmt.Sprint(rate), "-c", "1", out}
		}},
	}
}

// AvailableTools lists the capture tools present on this machine.
func AvailableTools() []Tool {
	var out []Tool
	for _, c := range candidates() {
		if p, err := exec.LookPath(c.name); err == nil {
			out = append(out, Tool{Name: c.name, Path: p})
		}
	}
	return out
}

// NewRecorder picks the first available capture tool.
func NewRecorder() (*Recorder, error) {
	for _, c := range candidates() {
		if _, err := exec.LookPath(c.name); err == nil {
			return &Recorder{tool: c.name, args: c.args}, nil
		}
	}
	return nil, fmt.Errorf("no audio capture tool found (looked for arecord, sox, rec, ffmpeg, afrecord)")
}

// ToolName names the backend in use, for diagnostics.
func (r *Recorder) ToolName() string { return r.tool }

// Start begins recording to path. It returns immediately; call Stop to
// finish the file.
func (r *Recorder) Start(path string, sampleRate int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cmd != nil {
		return fmt.Errorf("already recording")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, r.tool, r.args(path, sampleRate)...)
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		cancel()
		return fmt.Errorf("start %s: %w", r.tool, err)
	}
	r.cmd, r.cancel, r.path = cmd, cancel, path
	return nil
}

// Stop ends the recording and waits for the tool to flush the file.
func (r *Recorder) Stop() error {
	r.mu.Lock()
	cmd, cancel := r.cmd, r.cancel
	r.mu.Unlock()
	if cmd == nil {
		return fmt.Errorf("not recording")
	}
	if cmd.Process != nil {
		// Capture tools finish the WAV header on a clean signal.
		cmd.Process.Signal(os.Interrupt)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var err error
	select {
	case err = <-done:
	case <-time.After(5 * time.Second):
		cmd.Process.Kill()
		err = <-done
	}
	cancel()
	r.mu.Lock()
	r.cmd, r.cancel = nil, nil
	r.mu.Unlock()
	if err != nil {
		if _, ok := err.(*exec.ExitError); ok {
			return nil // interrupted as asked; the WAV file is complete
		}
		return err
	}
	return nil
}

// Path returns the file being written.
func (r *Recorder) Path() string { return r.path }
