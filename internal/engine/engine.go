// Package engine runs whisper.cpp as the transcription backend:
// locating or downloading the CLI and model, biasing recognition with a
// vocabulary prompt, and parsing the plain-text result. All processing
// is local; nothing the user says leaves the machine.
package engine

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ModelURL is the download location for a whisper.cpp ggml model name.
func ModelURL(name string) string {
	return "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-" + name + ".bin"
}

// Engine ties together a whisper.cpp binary and a model file.
type Engine struct {
	Bin       string // path to whisper-cli
	ModelPath string // path to the ggml .bin
}

// FindBin locates the whisper.cpp CLI: explicit override, then PATH
// under its common names, then voxpen's data dir.
func FindBin(override, dataDir string) string {
	if override != "" {
		return override
	}
	for _, name := range []string{"whisper-cli", "whisper.cpp", "whisper"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	p := filepath.Join(dataDir, "bin", "whisper-cli")
	if _, err := os.Stat(p); err == nil {
		return p
	}
	return ""
}

// ModelPath resolves a model setting (name or path) to a file,
// downloading the model into dataDir/models on first use.
func ResolveModel(model, dataDir string, download func(url, dest string) error) (string, error) {
	if model == "" {
		model = "tiny.en"
	}
	if filepath.IsAbs(model) || strings.HasSuffix(model, ".bin") {
		if _, err := os.Stat(model); err != nil {
			return "", fmt.Errorf("model file %s: %w", model, err)
		}
		return model, nil
	}
	dest := filepath.Join(dataDir, "models", "ggml-"+model+".bin")
	if _, err := os.Stat(dest); err == nil {
		return dest, nil
	}
	if download == nil {
		download = Download
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return "", err
	}
	tmp := dest + ".part"
	if err := download(ModelURL(model), tmp); err != nil {
		os.Remove(tmp)
		return "", fmt.Errorf("download model %s: %w", model, err)
	}
	return dest, os.Rename(tmp, dest)
}

// Download fetches url to dest with a plain HTTP GET.
func Download(url, dest string) error {
	resp, err := http.Get(url) // #nosec G107 - fixed huggingface URL
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %s", resp.Status)
	}
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, resp.Body)
	return err
}

// Prompt builds the whisper initial prompt from dictionary terms. The
// model nudges its spelling toward words it sees in the prompt, which is
// how the custom dictionary improves recognition, not just cleanup.
func Prompt(terms []string) string {
	if len(terms) == 0 {
		return ""
	}
	return "Vocabulary: " + strings.Join(terms, ", ") + "."
}

// Transcribe runs whisper-cli on wavPath and returns the spoken text.
// prompt may be empty. Output parsing keeps only the transcript: with
// -nt (no timestamps) whisper-cli prints the recognized text, one
// segment per line, mixed with progress lines we filter out.
func (e Engine) Transcribe(wavPath, prompt string) (string, error) {
	if e.Bin == "" {
		return "", fmt.Errorf("whisper.cpp CLI not found - run `voxpen doctor` for setup help")
	}
	args := []string{"-m", e.ModelPath, "-f", wavPath, "-nt", "-np", "-l", "en"}
	if prompt != "" {
		args = append(args, "--prompt", prompt)
	}
	cmd := exec.Command(e.Bin, args...)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("whisper-cli: %v: %s", err, strings.TrimSpace(errOut.String()))
	}
	return ParseOutput(out.String()), nil
}

// ParseOutput extracts the transcript from whisper-cli's stdout,
// dropping system info and blank lines.
func ParseOutput(s string) string {
	var lines []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "whisper_") || strings.HasPrefix(line, "ggml_") ||
			strings.HasPrefix(line, "system_info") || strings.HasPrefix(line, "main:") ||
			strings.HasPrefix(line, "register_backend") {
			continue
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, " ")
}
