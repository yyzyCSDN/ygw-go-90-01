package zone

import (
	"sync"

	"cobotsafe/internal/force"
	"cobotsafe/internal/model"
	"cobotsafe/internal/robot"
)

type Monitor struct {
	mu             sync.Mutex
	zones          map[string]*model.Zone
	robot          *robot.Controller
	detector       *force.Detector
	cachedTorque   float64
	cachedRevision uint64
}

func NewMonitor(r *robot.Controller, d *force.Detector) *Monitor {
	return &Monitor{
		zones:    map[string]*model.Zone{},
		robot:    r,
		detector: d,
	}
}

func (m *Monitor) AddZone(id string, minDistance, speedLimit float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.zones[id] = &model.Zone{
		ID:          id,
		State:       model.ZoneMonitored,
		MinDistance: minDistance,
		SpeedLimit:  speedLimit,
	}
}

func (m *Monitor) Zone(id string) (model.Zone, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	zone := m.zones[id]
	if zone == nil {
		return model.Zone{}, false
	}
	return *zone, true
}

func (m *Monitor) Enter(id string, distance float64) error {
	m.mu.Lock()
	zone := m.zones[id]
	if zone == nil {
		m.mu.Unlock()
		return model.ErrUnknownZone
	}
	zone.State = model.ZoneActive
	m.mu.Unlock()

	if zone.MinDistance > 0 && distance < zone.MinDistance {
		m.ApplyConstraint(model.ModeCollaborative, m.robot.SafeSpeed(zone.SpeedLimit))
	}
	return nil
}

// ApplyConstraint clamps the speed for the collaborative mode and commits
// both mode and speed in a single atomic critical section on the controller.
// Committing the pair together (rather than as separate SetMode + SetSpeed
// calls) prevents a concurrent host-driven mode switch from interleaving
// between the two writes and leaving the panel showing a mode/speed pair
// assembled from two different writers.
func (m *Monitor) ApplyConstraint(mode model.RobotMode, speed float64) {
	if mode == model.ModeCollaborative {
		if speed > 0.5 {
			speed = 0.5
		}
	}
	_ = m.robot.SetMotion(mode, speed)
}

func (m *Monitor) Evaluate() {
	m.mu.Lock()
	revision := m.detector.Revision()
	if revision != m.cachedRevision {
		reading := m.detector.Latest()
		m.cachedTorque = reading.Torque
		m.cachedRevision = revision
	}
	torque := m.cachedTorque
	var active *model.Zone
	for _, zone := range m.zones {
		if zone.State == model.ZoneActive {
			active = zone
			break
		}
	}
	m.mu.Unlock()

	if active == nil {
		return
	}
	if m.detector.Exceeds(model.SensorReading{Torque: torque}) {
		m.robot.ApplyState(model.ModeStopped, 0)
		return
	}
	m.robot.ApplyState(model.ModeCollaborative, active.SpeedLimit)
}

