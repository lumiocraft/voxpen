// voxpen - push-to-talk dictation that writes like you do.
//
// Hold a key, talk, let go: the transcribed text lands in the focused
// field, restyled for the app you are in (email, chat, code), with your
// custom dictionary applied. Fully offline via whisper.cpp. No logs, no
// accounts, no network beyond the one-time model download.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/lumiocraft/voxpen/internal/appdetect"
	"github.com/lumiocraft/voxpen/internal/audio"
	"github.com/lumiocraft/voxpen/internal/config"
	"github.com/lumiocraft/voxpen/internal/dict"
	"github.com/lumiocraft/voxpen/internal/doctor"
	"github.com/lumiocraft/voxpen/internal/engine"
	"github.com/lumiocraft/voxpen/internal/paste"
	"github.com/lumiocraft/voxpen/internal/ptt"
	"github.com/lumiocraft/voxpen/internal/style"
)

var version = "1.0.0"

const usage = `voxpen - push-to-talk dictation, offline and private

Usage:
  voxpen daemon                 run the push-to-talk daemon (drive it with press/release)
  voxpen press|release|toggle   signal the daemon from any hotkey tool
  voxpen listen                 terminal mode: Enter to start, Enter to stop
  voxpen transcribe <file.wav>  transcribe and style an existing recording
  voxpen models pull            download the speech model (~75 MB, one time)
  voxpen doctor                 diagnose mic, paste and permission problems
  voxpen profiles               list style profiles and per-app mapping
  voxpen version                print the version

Flags for transcribe/listen/daemon:
  --profile NAME   style profile: email, chat, code, raw (default: auto from focused app)
  --print          print the text instead of pasting it
  --config PATH    config file (default: ~/.config/voxpen/config.json)
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	cmd := os.Args[1]
	args := os.Args[2:]
	switch cmd {
	case "version", "--version", "-v":
		fmt.Println("voxpen", version, runtime.GOOS+"/"+runtime.GOARCH)
	case "doctor":
		cfg, _ := config.Load(config.Path())
		checks := doctor.Run(doctor.Collect(cfg, config.DataDir()))
		fmt.Print(doctor.Format(checks))
		if doctor.AnyFailed(checks) {
			os.Exit(1) // nonzero when problems are found: scriptable
		}
	case "models":
		cmdModels(args)
	case "profiles":
		cmdProfiles()
	case "transcribe":
		cmdTranscribe(args)
	case "listen":
		cmdListen(args)
	case "daemon":
		cmdDaemon(args)
	case "press", "release", "toggle", "status":
		reply, err := ptt.Send(ptt.SocketPath(), cmd)
		if err != nil {
			fmt.Fprintf(os.Stderr, "voxpen: daemon not running (%v)\n", err)
			os.Exit(1)
		}
		fmt.Println(reply)
	default:
		fmt.Fprintf(os.Stderr, "voxpen: unknown command %q\n\n%s", cmd, usage)
		os.Exit(2)
	}
}

func commonFlags(args []string) (*config.Config, string, bool, *flag.FlagSet) {
	fs := flag.NewFlagSet("voxpen", flag.ExitOnError)
	profile := fs.String("profile", "", "style profile")
	printOnly := fs.Bool("print", false, "print instead of paste")
	cfgPath := fs.String("config", config.Path(), "config file")
	fs.Parse(args)
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "voxpen: config: %v\n", err)
		os.Exit(2)
	}
	return &cfg, *profile, *printOnly, fs
}

// pipeline bundles the pieces every command needs.
type pipeline struct {
	cfg  *config.Config
	eng  engine.Engine
	d    dict.Dict
	prof style.Profile
}

func buildPipeline(cfg *config.Config, profileOverride string) (*pipeline, error) {
	profName := profileOverride
	if profName == "" {
		profName = cfg.ProfileFor(appdetect.Probe())
	}
	prof, ok := style.Profiles[profName]
	if !ok {
		return nil, fmt.Errorf("unknown profile %q (choose: email, chat, code, raw)", profName)
	}
	if prof.Name == "email" && cfg.SignOff != "" {
		prof.SignOff = cfg.SignOff
	}
	dPath := cfg.Dictionary
	if dPath == "" {
		dPath = filepath.Join(config.Dir(), "dictionary.txt")
	}
	d, err := dict.Load(dPath)
	if err != nil {
		return nil, fmt.Errorf("dictionary: %w", err)
	}
	bin := engine.FindBin(cfg.WhisperBin, config.DataDir())
	modelPath, err := engine.ResolveModel(cfg.Model, config.DataDir(), nil)
	if err != nil {
		return nil, err
	}
	return &pipeline{
		cfg:  cfg,
		eng:  engine.Engine{Bin: bin, ModelPath: modelPath},
		d:    d,
		prof: prof,
	}, nil
}

// runWAV transcribes one WAV and delivers the styled text.
func (p *pipeline) runWAV(wavPath string, printOnly bool) (string, error) {
	info, err := audio.InspectWAV(wavPath)
	if err != nil {
		return "", fmt.Errorf("%s: %w", wavPath, err)
	}
	if info.Duration < 0.15 {
		return "", fmt.Errorf("recording too short (%.2fs) - hold the key while you talk", info.Duration)
	}
	modelName := filepath.Base(p.eng.ModelPath)
	fmt.Fprintf(os.Stderr, "voxpen: %.1fs of audio, profile %s, %d dictionary terms, model %s - transcribing...\n",
		info.Duration, p.prof.Name, len(p.d.Entries), modelName)
	raw, err := p.eng.Transcribe(wavPath, engine.Prompt(p.d.Terms()))
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(raw) == "" {
		return "", fmt.Errorf("nothing recognized - speak closer to the mic, or try a larger model (config: model = base.en)")
	}
	text := p.prof.Rewrite(raw, p.d.Apply)
	if printOnly {
		fmt.Println(text)
		return text, nil
	}
	b := paste.Pick()
	if err := paste.Deliver(b, text, time.Duration(p.cfg.PasteRestoreMS)*time.Millisecond); err != nil {
		fmt.Println(text) // never lose the dictation
		return text, err
	}
	fmt.Println(text)
	return text, nil
}

func cmdTranscribe(args []string) {
	cfg, prof, printOnly, fs := commonFlags(args)
	files := fs.Args()
	if len(files) != 1 {
		fmt.Fprintln(os.Stderr, "usage: voxpen transcribe [--profile P] [--print] <file.wav>")
		os.Exit(2)
	}
	p, err := buildPipeline(cfg, prof)
	if err != nil {
		fmt.Fprintln(os.Stderr, "voxpen:", err)
		os.Exit(1)
	}
	if _, err := p.runWAV(files[0], printOnly); err != nil {
		fmt.Fprintln(os.Stderr, "voxpen:", err)
		os.Exit(1)
	}
}

func cmdListen(args []string) {
	cfg, prof, printOnly, _ := commonFlags(args)
	p, err := buildPipeline(cfg, prof)
	if err != nil {
		fmt.Fprintln(os.Stderr, "voxpen:", err)
		os.Exit(1)
	}
	rec, err := audio.NewRecorder()
	if err != nil {
		fmt.Fprintln(os.Stderr, "voxpen:", err)
		os.Exit(1)
	}
	fmt.Printf("voxpen %s | profile: %s | mic: %s\n", version, p.prof.Name, rec.ToolName())
	for {
		fmt.Print("Enter to start talking... ")
		if _, err := fmt.Scanln(); err != nil {
			fmt.Println()
			return // EOF
		}
		wav := filepath.Join(os.TempDir(), "voxpen-listen.wav")
		if err := rec.Start(wav, cfg.SampleRate); err != nil {
			fmt.Fprintln(os.Stderr, "voxpen:", err)
			continue
		}
		fmt.Print("recording - Enter to stop... ")
		fmt.Scanln()
		if err := rec.Stop(); err != nil {
			fmt.Fprintln(os.Stderr, "voxpen:", err)
			continue
		}
		fmt.Println("transcribing...")
		if _, err := p.runWAV(wav, printOnly); err != nil {
			fmt.Fprintln(os.Stderr, "voxpen:", err)
		}
	}
}

func cmdDaemon(args []string) {
	cfg, prof, printOnly, _ := commonFlags(args)
	p, err := buildPipeline(cfg, prof)
	if err != nil {
		fmt.Fprintln(os.Stderr, "voxpen:", err)
		os.Exit(1)
	}
	rec, err := audio.NewRecorder()
	if err != nil {
		fmt.Fprintln(os.Stderr, "voxpen:", err)
		os.Exit(1)
	}
	wav := filepath.Join(os.TempDir(), "voxpen-daemon.wav")
	m := ptt.NewMachine()
	m.OnStart = func() error { return rec.Start(wav, cfg.SampleRate) }
	m.OnStop = func() (string, error) {
		if err := rec.Stop(); err != nil {
			return "", err
		}
		return wav, nil
	}
	m.OnProcess = func(w string) error {
		_, err := p.runWAV(w, printOnly)
		return err
	}
	sock := ptt.SocketPath()
	stop := make(chan struct{})
	fmt.Printf("voxpen daemon listening on %s (profile: %s)\n", sock, p.prof.Name)
	fmt.Println("bind your hotkey to: voxpen press  /  voxpen release  (or: voxpen toggle)")
	if err := m.Serve(sock, stop); err != nil {
		fmt.Fprintln(os.Stderr, "voxpen:", err)
		os.Exit(1)
	}
}

func cmdModels(args []string) {
	if len(args) == 1 && args[0] == "pull" {
		cfg, _ := config.Load(config.Path())
		model := cfg.Model
		if model == "" {
			model = "tiny.en"
		}
		fmt.Printf("downloading ggml-%s.bin (one time)...\n", model)
		p, err := engine.ResolveModel(model, config.DataDir(), nil)
		if err != nil {
			fmt.Fprintln(os.Stderr, "voxpen:", err)
			os.Exit(1)
		}
		fmt.Println("model ready:", p)
		return
	}
	fmt.Fprintln(os.Stderr, "usage: voxpen models pull")
	os.Exit(2)
}

func cmdProfiles() {
	fmt.Println("style profiles:")
	for _, name := range []string{"email", "chat", "code", "raw"} {
		p := style.Profiles[name]
		fmt.Printf("  %-6s %s\n", name, profileSummary(p))
	}
	cfg, _ := config.Load(config.Path())
	fmt.Println("\nper-app mapping (first match wins):")
	for _, r := range cfg.AppProfiles {
		fmt.Printf("  window contains %-12q -> %s\n", r.Match, r.Profile)
	}
	fmt.Printf("  default%-19s -> %s\n", "", cfg.Profile)
}

func profileSummary(p style.Profile) string {
	var bits []string
	if p.Capitalize {
		bits = append(bits, "sentence case")
	}
	if p.ForceLowercase {
		bits = append(bits, "lowercase")
	}
	if p.DropFillers {
		bits = append(bits, "drops fillers")
	}
	if p.TrimEndPunct {
		bits = append(bits, "no trailing period")
	}
	if len(bits) == 0 {
		return "transcript as recognized"
	}
	return strings.Join(bits, ", ")
}
