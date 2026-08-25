package zone

import (
	"sync"
	"testing"

	"cobotsafe/internal/alarm"
	"cobotsafe/internal/fence"
	"cobotsafe/internal/force"
	"cobotsafe/internal/model"
	"cobotsafe/internal/record"
	"cobotsafe/internal/robot"
)

type fakeDriver struct{}

func (fakeDriver) Enable(string) error { return nil }

func TestZoneModeStateNoOverwrite(t *testing.T) {
	for i := 0; i < 50; i++ {
		a := alarm.NewManager()
		j := record.NewJournal(t.TempDir())
	defer j.Close()
		d := force.NewDetector(80)
		f := fence.NewInterlock()
		f.RegisterDoor("main")
		r := robot.NewController(a, j, d, f, fakeDriver{})
		m := NewMonitor(r, d)
		m.AddZone("A", 1.5, 0.3)
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); m.ApplyConstraint(model.ModeCollaborative, 0.3) }()
		go func() { defer wg.Done(); _ = r.SetMode(model.ModeAutomatic) }()
		wg.Wait()
		s := r.Status()
		switch s.Mode {
		case model.ModeCollaborative:
			if s.Speed != 0.3 {
				t.Fatalf("collaborative speed %v, want 0.3", s.Speed)
			}
		case model.ModeAutomatic:
			if s.Speed != 1.0 {
				t.Fatalf("automatic speed %v, want 1.0", s.Speed)
			}
		}
	}
}
