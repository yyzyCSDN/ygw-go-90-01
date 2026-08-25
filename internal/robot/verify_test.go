package robot

import (
	"testing"

	"cobotsafe/internal/alarm"
	"cobotsafe/internal/fence"
	"cobotsafe/internal/force"
	"cobotsafe/internal/model"
	"cobotsafe/internal/record"
)

type fakeDriver struct{}

func (fakeDriver) Enable(string) error { return nil }

func TestRecoveryUsesLatestSnapshot(t *testing.T) {
	a := alarm.NewManager()
	j := record.NewJournal(t.TempDir())
	defer j.Close()
	d := force.NewDetector(80)
	f := fence.NewInterlock()
	f.RegisterDoor("main")
	r := NewController(a, j, d, f, fakeDriver{})
	_ = r.SetMode(model.ModeAutomatic)
	r.TakeSnapshot()
	_ = r.SetMode(model.ModeCollaborative)
	r.Restore()
	if r.Mode() != model.ModeAutomatic {
		t.Fatalf("restored mode %q, want automatic", r.Mode())
	}
}
