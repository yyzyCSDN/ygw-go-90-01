package robot

import (
	"sort"

	"cobotsafe/internal/model"
)

type JointLimit struct {
	MinTorque float64
	MaxTorque float64
	MaxSpeed  float64
}

type Limits struct {
	mu     chan struct{}
	joints map[string]JointLimit
}

func NewLimits() *Limits {
	return &Limits{mu: make(chan struct{}, 1), joints: map[string]JointLimit{}}
}

func (l *Limits) Set(name string, limit JointLimit) {
	l.mu <- struct{}{}
	l.joints[name] = limit
	<-l.mu
}

func (l *Limits) Get(name string) (JointLimit, bool) {
	l.mu <- struct{}{}
	defer func() { <-l.mu }()
	limit, ok := l.joints[name]
	return limit, ok
}

func (l *Limits) Names() []string {
	l.mu <- struct{}{}
	defer func() { <-l.mu }()
	names := make([]string, 0, len(l.joints))
	for name := range l.joints {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}





func (c *Controller) ReportLimits(limits *Limits) []string {
	var violations []string
	for _, name := range limits.Names() {
		limit, _ := limits.Get(name)
		joint, ok := c.Joint(name)
		if !ok {
			continue
		}
		if joint.Torque > limit.MaxTorque || joint.Torque < limit.MinTorque {
			violations = append(violations, name)
		}
	}
	sort.Strings(violations)
	return violations
}

func (c *Controller) ModeSpeedProfile() map[model.RobotMode]float64 {
	return map[model.RobotMode]float64{
		model.ModeManual:        0.2,
		model.ModeAutomatic:     1.0,
		model.ModeCollaborative: 0.5,
		model.ModeStopped:       0,
		model.ModeRecovered:     0,
	}
}
