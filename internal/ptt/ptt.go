// Package ptt is the push-to-talk core: a tiny state machine (idle ->
// recording -> processing) driven by press/release events. The daemon
// exposes those events on a Unix socket, so any hotkey tool, desktop
// shortcut or stream deck can drive dictation with `voxpen press` and
// `voxpen release` - voxpen needs no input-hooking permissions of its
// own.
package ptt

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// State of the dictation machine.
type State int

const (
	Idle State = iota
	Recording
	Processing
)

func (s State) String() string {
	switch s {
	case Idle:
		return "idle"
	case Recording:
		return "recording"
	case Processing:
		return "processing"
	}
	return "unknown"
}

// Machine is the push-to-talk state machine. The callbacks do the real
// work; the machine only guarantees sane transitions.
type Machine struct {
	mu    sync.Mutex
	state State
	// OnStart begins capture. OnStop ends capture and returns the audio
	// file to process. OnProcess turns the file into delivered text.
	OnStart   func() error
	OnStop    func() (string, error)
	OnProcess func(wavPath string) error
}

// NewMachine builds an idle machine.
func NewMachine() *Machine { return &Machine{} }

// State reports the current state.
func (m *Machine) State() State {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state
}

// Press starts a dictation. A second press while recording is ignored
// (auto-repeat from held keys lands here).
func (m *Machine) Press() error {
	m.mu.Lock()
	if m.state != Idle {
		m.mu.Unlock()
		return nil
	}
	m.state = Recording
	m.mu.Unlock()
	if m.OnStart != nil {
		if err := m.OnStart(); err != nil {
			m.mu.Lock()
			m.state = Idle
			m.mu.Unlock()
			return err
		}
	}
	return nil
}

// Release ends the capture and hands the audio to processing.
func (m *Machine) Release() error {
	m.mu.Lock()
	if m.state != Recording {
		m.mu.Unlock()
		return nil
	}
	m.state = Processing
	m.mu.Unlock()
	var wav string
	var err error
	if m.OnStop != nil {
		wav, err = m.OnStop()
	}
	if err == nil && m.OnProcess != nil && wav != "" {
		err = m.OnProcess(wav)
	}
	m.mu.Lock()
	m.state = Idle
	m.mu.Unlock()
	return err
}

// SocketPath is where the daemon listens.
func SocketPath() string {
	if d := os.Getenv("XDG_RUNTIME_DIR"); d != "" {
		return filepath.Join(d, "voxpen.sock")
	}
	return filepath.Join(os.TempDir(), fmt.Sprintf("voxpen-%d.sock", os.Getuid()))
}

// Serve listens on the socket and dispatches one-word commands
// (press, release, toggle, status) to the machine until stop closes.
func (m *Machine) Serve(sock string, stop <-chan struct{}) error {
	os.Remove(sock)
	ln, err := net.Listen("unix", sock)
	if err != nil {
		return err
	}
	defer os.Remove(sock)
	go func() {
		<-stop
		ln.Close()
	}()
	for {
		conn, err := ln.Accept()
		if err != nil {
			select {
			case <-stop:
				return nil
			default:
				return err
			}
		}
		go m.handle(conn)
	}
}

func (m *Machine) handle(conn net.Conn) {
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	line, _ := bufio.NewReader(conn).ReadString('\n')
	cmd := string([]byte(trimLine(line)))
	var err error
	switch cmd {
	case "press":
		err = m.Press()
	case "release":
		err = m.Release()
	case "toggle":
		if m.State() == Recording {
			err = m.Release()
		} else {
			err = m.Press()
		}
	case "status":
		// answered below
	default:
		err = fmt.Errorf("unknown command %q", cmd)
	}
	if err != nil {
		fmt.Fprintf(conn, "error: %v\n", err)
		return
	}
	fmt.Fprintf(conn, "ok %s\n", m.State())
}

func trimLine(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != '\n' && s[i] != '\r' && s[i] != ' ' && s[i] != '\t' {
			out = append(out, s[i])
		}
	}
	return string(out)
}

// Send delivers one command to a running daemon and returns its reply.
func Send(sock, cmd string) (string, error) {
	conn, err := net.DialTimeout("unix", sock, 2*time.Second)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := fmt.Fprintln(conn, cmd); err != nil {
		return "", err
	}
	reply, _ := bufio.NewReader(conn).ReadString('\n')
	return strings.TrimSpace(reply), nil
}
