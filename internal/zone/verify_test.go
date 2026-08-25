package zone

import (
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

func TestForceCacheInvalidatedOnTelemetry(t *testing.T) {
	a := alarm.NewManager()
	j := record.NewJournal(t.TempDir())
	defer j.Close()
	d := force.NewDetector(80)
	f := fence.NewInterlock()
	f.RegisterDoor("main")
	r := robot.NewController(a, j, d, f, fakeDriver{})
	m := NewMonitor(r, d)
	m.AddZone("A", 1.5, 0.3)
	_ = m.Enter("A", 1.0)
	d.Telemetry(model.SensorReading{ZoneID: "A", Distance: 1.0, Torque: 40, OK: true})
	m.Evaluate()
	d.Telemetry(model.SensorReading{ZoneID: "A", Distance: 1.0, Torque: 120, OK: true})
	m.Evaluate()
	if r.Mode() != model.ModeStopped {
		t.Fatalf("robot should stop after torque exceeds limit, mode=%q", r.Mode())
	}
}
