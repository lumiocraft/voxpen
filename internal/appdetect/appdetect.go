// Package appdetect finds the focused window's title so voxpen can pick
// the right style profile for the app the user is dictating into.
package appdetect

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Probe returns the focused window title. It is a variable so tests can
// stub the desktop.
var Probe = probe

func probe() string {
	switch runtime.GOOS {
	case "linux":
		if os.Getenv("XDG_SESSION_TYPE") == "wayland" {
			// Wayland has no standard focused-window query; compositors
			// expose it differently. Try the common tools, else give up
			// quietly and let the default profile apply.
			for _, cmd := range [][]string{
				{"swaymsg", "-t", "get_tree"},
				{"hyprctl", "activewindow"},
			} {
				if out, err := exec.Command(cmd[0], cmd[1:]...).Output(); err == nil {
					if t := firstQuoted(out); t != "" {
						return t
					}
				}
			}
			return ""
		}
		if out, err := exec.Command("xdotool", "getactivewindow", "getwindowname").Output(); err == nil {
			return strings.TrimSpace(string(out))
		}
	case "darwin":
		script := `tell application "System Events" to get name of first application process whose frontmost is true`
		if out, err := exec.Command("osascript", "-e", script).Output(); err == nil {
			return strings.TrimSpace(string(out))
		}
	case "windows":
		script := `(Get-Process | Where-Object {$_.MainWindowTitle -ne ""} | Select-Object -First 1).MainWindowTitle`
		if out, err := exec.Command("powershell", "-NoProfile", "-Command", script).Output(); err == nil {
			return strings.TrimSpace(string(out))
		}
	}
	return ""
}

// firstQuoted pulls the first "..." string out of a JSON-ish blob.
func firstQuoted(b []byte) string {
	s := string(b)
	i := strings.Index(s, `"`)
	if i < 0 {
		return ""
	}
	j := strings.Index(s[i+1:], `"`)
	if j < 0 {
		return ""
	}
	return s[i+1 : i+1+j]
}
