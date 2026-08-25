package zone

import (
	"testing"

	"cobotsafe/internal/alarm"
	"cobotsafe/internal/fence"
	"cobotsafe/internal/force"
	"cobotsafe/internal/record"
	"cobotsafe/internal/robot"
)

type fakeDriver struct{}

func (fakeDriver) Enable(string) error { return nil }

func TestUnknownZoneNoNilPanic(t *testing.T) {
	a := alarm.NewManager()
	j := record.NewJournal(t.TempDir())
	defer j.Close()
	d := force.NewDetector(80)
	f := fence.NewInterlock()
	f.RegisterDoor("main")
	r := robot.NewController(a, j, d, f, fakeDriver{})
	m := NewMonitor(r, d)
	err := m.Enter("missing", 1.0)
	if err == nil {
		t.Fatalf("expected error for unknown zone")
	}
}
