package paste

import (
	"testing"
	"time"
)

// fakeBackend records calls the way a real clipboard tool would behave.
type fakeBackend struct {
	Backend
	log       []string
	clip      string
	restoreFn func()
}

func newFake() *fakeBackend {
	f := &fakeBackend{}
	f.Name = "fake"
	f.restore = true
	f.get = func() (string, error) { return f.clip, nil }
	f.set = func(s string) error { f.clip = s; f.log = append(f.log, "set:"+s); return nil }
	f.typeIn = func(s string) error { f.log = append(f.log, "type:"+s); return nil }
	return f
}

func TestDeliverPrefersTyping(t *testing.T) {
	f := newFake()
	f.clip = "user had this copied"
	if err := Deliver(&f.Backend, "hello world", 10*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if f.log[0] != "type:hello world" {
		t.Errorf("did not type directly: %v", f.log)
	}
	time.Sleep(50 * time.Millisecond)
	if f.clip != "user had this copied" {
		t.Errorf("clipboard not restored, holds %q", f.clip)
	}
}

func TestDeliverFallsBackToKeystroke(t *testing.T) {
	f := newFake()
	f.typeIn = nil
	pressed := false
	f.press = func() error { pressed = true; return nil }
	if err := Deliver(&f.Backend, "via clipboard", time.Second); err != nil {
		t.Fatal(err)
	}
	if !pressed || f.clip != "via clipboard" {
		t.Errorf("keystroke path: pressed=%v clip=%q", pressed, f.clip)
	}
}

func TestDeliverNilBackend(t *testing.T) {
	if err := Deliver(nil, "x", time.Second); err == nil {
		t.Error("nil backend accepted")
	}
}
