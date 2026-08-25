package robot

import (
	"errors"
	"testing"

	"cobotsafe/internal/alarm"
	"cobotsafe/internal/fence"
	"cobotsafe/internal/force"
	"cobotsafe/internal/record"
)

type failingDriver struct{}

func (failingDriver) Enable(name string) error { return errors.New("servo fault") }

func TestServoErrorNotSwallowed(t *testing.T) {
	a := alarm.NewManager()
	j := record.NewJournal(t.TempDir())
	defer j.Close()
	d := force.NewDetector(80)
	f := fence.NewInterlock()
	f.RegisterDoor("main")
	r := NewController(a, j, d, f, failingDriver{})
	if err := r.EnableServo("j1"); err == nil {
		t.Fatalf("expected error from servo enable")
	}
	if r.ServoEnabled() {
		t.Fatalf("servo should not be reported enabled")
	}
	joint, ok := r.Joint("j1")
	if !ok || joint.Enabled {
		t.Fatalf("joint should be disabled after failed enable")
	}
}
