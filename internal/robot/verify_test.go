package robot

import (
	"errors"
	"testing"

	"cobotsafe/internal/alarm"
	"cobotsafe/internal/fence"
	"cobotsafe/internal/force"
	"cobotsafe/internal/record"
)

type partialDriver struct{}

func (partialDriver) Enable(name string) error {
	if name == "j2" {
		return errors.New("servo fault")
	}
	return nil
}

func TestJointEnablePartialFailureIsolated(t *testing.T) {
	a := alarm.NewManager()
	j := record.NewJournal(t.TempDir())
	defer j.Close()
	d := force.NewDetector(80)
	f := fence.NewInterlock()
	f.RegisterDoor("main")
	r := NewController(a, j, d, f, partialDriver{})
	if err := r.EnableServos([]string{"j1", "j2", "j3"}); err == nil {
		t.Fatalf("expected error for partial failure")
	}
	if r.ServoEnabled() {
		t.Fatalf("servo should not be enabled after partial failure")
	}
	if !a.Isolated("j2") {
		t.Fatalf("failed joint should be isolated")
	}
}
