package ptt

import (
	"path/filepath"
	"testing"
	"time"
)

func TestStateMachine(t *testing.T) {
	var events []string
	m := NewMachine()
	m.OnStart = func() error { events = append(events, "start"); return nil }
	m.OnStop = func() (string, error) { events = append(events, "stop"); return "x.wav", nil }
	m.OnProcess = func(w string) error { events = append(events, "process:"+w); return nil }

	if m.State() != Idle {
		t.Fatal("not idle at start")
	}
	m.Release() // release without press: no-op
	if len(events) != 0 {
		t.Fatal("release without press did work")
	}
	if err := m.Press(); err != nil {
		t.Fatal(err)
	}
	if m.State() != Recording {
		t.Fatal("not recording after press")
	}
	m.Press() // key auto-repeat: no-op
	if err := m.Release(); err != nil {
		t.Fatal(err)
	}
	if m.State() != Idle {
		t.Fatal("not idle after release")
	}
	want := []string{"start", "stop", "process:x.wav"}
	if len(events) != len(want) {
		t.Fatalf("events %v, want %v", events, want)
	}
	for i := range want {
		if events[i] != want[i] {
			t.Fatalf("events %v, want %v", events, want)
		}
	}
}

func TestToggle(t *testing.T) {
	m := NewMachine()
	sock := filepath.Join(t.TempDir(), "voxpen.sock")
	stop := make(chan struct{})
	defer close(stop)
	go m.Serve(sock, stop)
	// wait for the socket to exist
	for i := 0; i < 50; i++ {
		if _, err := Send(sock, "status"); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	reply, err := Send(sock, "toggle")
	if err != nil {
		t.Fatal(err)
	}
	if reply != "ok recording" {
		t.Errorf("toggle on: %q", reply)
	}
	reply, err = Send(sock, "toggle")
	if err != nil {
		t.Fatal(err)
	}
	if reply != "ok idle" {
		t.Errorf("toggle off: %q", reply)
	}
	if _, err := Send(sock, "nonsense"); err != nil {
		t.Fatal(err)
	}
}
