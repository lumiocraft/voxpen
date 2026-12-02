// Package paste delivers dictated text into the focused field and then
// puts the user's clipboard back the way it found it. It uses the
// platform's own tools (xclip/xdotool, wl-clipboard/wtype, pbcopy,
// PowerShell) so the binary stays small and each backend is diagnosable
// by `voxpen doctor`.
package paste

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"
)

// Backend is one clipboard/typing implementation.
type Backend struct {
	Name    string
	get     func() (string, error)
	set     func(string) error
	press   func() error // send Ctrl+V (or Cmd+V)
	typeIn  func(string) error
	restore bool // whether clipboard restore is supported
}

var runOut = func(name string, args ...string) (string, error) {
	b, err := exec.Command(name, args...).Output()
	return string(b), err
}

var runIn = func(input, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	go func() {
		defer stdin.Close()
		stdin.Write([]byte(input))
	}()
	return cmd.Run()
}

func xclipBackend() *Backend {
	if _, err := exec.LookPath("xclip"); err != nil {
		return nil
	}
	b := &Backend{Name: "xclip+xdotool", restore: true}
	b.get = func() (string, error) { return runOut("xclip", "-selection", "clipboard", "-o") }
	b.set = func(s string) error { return runIn(s, "xclip", "-selection", "clipboard", "-i") }
	if _, err := exec.LookPath("xdotool"); err == nil {
		b.press = func() error { return runIn("", "xdotool", "key", "--clearmodifiers", "ctrl+v") }
		b.typeIn = func(s string) error {
			return runIn("", "xdotool", "type", "--clearmodifiers", "--delay", "12", "--", s)
		}
	}
	return b
}

func waylandBackend() *Backend {
	if _, err := exec.LookPath("wl-copy"); err != nil {
		return nil
	}
	b := &Backend{Name: "wl-clipboard", restore: true}
	b.get = func() (string, error) { return runOut("wl-paste", "-n") }
	b.set = func(s string) error { return runIn(s, "wl-copy") }
	if _, err := exec.LookPath("wtype"); err == nil {
		b.typeIn = func(s string) error { return runIn("", "wtype", "--", s) }
		b.press = func() error { return runIn("", "wtype", "-M", "ctrl", "-k", "v", "-m", "ctrl") }
	}
	return b
}

func macBackend() *Backend {
	if _, err := exec.LookPath("pbcopy"); err != nil {
		return nil
	}
	b := &Backend{Name: "pbcopy+osascript", restore: true}
	b.get = func() (string, error) { return runOut("pbpaste") }
	b.set = func(s string) error { return runIn(s, "pbcopy") }
	b.press = func() error {
		return runIn("", "osascript", "-e", `tell application "System Events" to keystroke "v" using command down`)
	}
	return b
}

func windowsBackend() *Backend {
	if _, err := exec.LookPath("powershell"); err != nil {
		return nil
	}
	b := &Backend{Name: "powershell", restore: true}
	b.get = func() (string, error) { return runOut("powershell", "-NoProfile", "-Command", "Get-Clipboard") }
	b.set = func(s string) error {
		return runIn("", "powershell", "-NoProfile", "-Command", "Set-Clipboard -Value @'\n"+s+"\n'@")
	}
	b.press = func() error {
		return runIn("", "powershell", "-NoProfile", "-Command",
			`Add-Type -AssemblyName System.Windows.Forms; [System.Windows.Forms.SendKeys]::SendWait("^v")`)
	}
	return b
}

// Pick chooses the best backend for this desktop.
func Pick() *Backend {
	switch runtime.GOOS {
	case "darwin":
		return macBackend()
	case "windows":
		return windowsBackend()
	default:
		if os.Getenv("XDG_SESSION_TYPE") == "wayland" || os.Getenv("WAYLAND_DISPLAY") != "" {
			if b := waylandBackend(); b != nil {
				return b
			}
		}
		if b := xclipBackend(); b != nil {
			return b
		}
		return waylandBackend() // last try, for tool-only Wayland sessions
	}
}

// Available reports which paste-related tools exist, for doctor.
func Available() map[string]bool {
	out := map[string]bool{}
	for _, t := range []string{"xclip", "xdotool", "wl-copy", "wl-paste", "wtype", "ydotool", "pbcopy", "powershell"} {
		_, err := exec.LookPath(t)
		out[t] = err == nil
	}
	return out
}

// Deliver puts text into the focused field: type it directly when the
// backend supports typing (most reliable), else set the clipboard and
// send the paste keystroke. Afterwards the previous clipboard contents
// are restored so dictation never clobbers what the user had copied.
func Deliver(b *Backend, text string, restoreAfter time.Duration) error {
	if b == nil {
		return fmt.Errorf("no clipboard tool found - run `voxpen doctor` for setup help")
	}
	var prev string
	if b.restore {
		prev, _ = b.get() // best effort; an empty clipboard is fine
	}
	if b.typeIn != nil {
		if err := b.typeIn(text); err != nil {
			return fmt.Errorf("%s type: %w", b.Name, err)
		}
	} else if b.press != nil {
		if err := b.set(text); err != nil {
			return fmt.Errorf("%s set clipboard: %w", b.Name, err)
		}
		if err := b.press(); err != nil {
			return fmt.Errorf("%s paste keystroke: %w", b.Name, err)
		}
	} else {
		if err := b.set(text); err != nil {
			return fmt.Errorf("%s set clipboard: %w", b.Name, err)
		}
		return nil // clipboard holds the text; user pastes manually
	}
	if b.restore && prev != "" && prev != text {
		time.AfterFunc(restoreAfter, func() { b.set(prev) })
	}
	return nil
}
