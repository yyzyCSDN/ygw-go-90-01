package robot

import (
	"sort"
	"sync"

	"cobotsafe/internal/alarm"
	"cobotsafe/internal/fence"
	"cobotsafe/internal/force"
	"cobotsafe/internal/model"
	"cobotsafe/internal/record"
)

type ServoDriver interface {
	Enable(name string) error
}

type Controller struct {
	mu           sync.Mutex
	mode         model.RobotMode
	speed        float64
	servoEnabled bool
	joints       map[string]*model.Joint
	alarm        *alarm.Manager
	journal      *record.Journal
	detector     *force.Detector
	fence        *fence.Interlock
	driver       ServoDriver
	snapshot     model.RobotStatus
}

func NewController(a *alarm.Manager, j *record.Journal, d *force.Detector, f *fence.Interlock, drv ServoDriver) *Controller {
	return &Controller{
		mode:     model.ModeManual,
		speed:    0,
		joints:   map[string]*model.Joint{},
		alarm:    a,
		journal:  j,
		detector: d,
		fence:    f,
		driver:   drv,
	}
}

func (c *Controller) Mode() model.RobotMode {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.mode
}

func (c *Controller) Speed() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.speed
}

func (c *Controller) ServoEnabled() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.servoEnabled
}

func (c *Controller) Status() model.RobotStatus {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.statusLocked()
}

func (c *Controller) statusLocked() model.RobotStatus {
	joints := make([]model.Joint, 0, len(c.joints))
	for _, joint := range c.joints {
		joints = append(joints, *joint)
	}
	sort.Slice(joints, func(i, k int) bool { return joints[i].Name < joints[k].Name })
	return model.RobotStatus{
		Mode:         c.mode,
		Speed:        c.speed,
		ServoEnabled: c.servoEnabled,
		Joints:       joints,
	}
}

func (c *Controller) defaultSpeed(mode model.RobotMode) float64 {
	switch mode {
	case model.ModeAutomatic:
		return 1.0
	case model.ModeCollaborative:
		return 0.5
	default:
		return 0
	}
}

func (c *Controller) SetMode(mode model.RobotMode) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !model.ValidRobotMode(mode) {
		return model.ErrStateWriteback
	}
	if mode == model.ModeCollaborative && !c.fence.AllClosed() {
		return model.ErrFenceOpen
	}
	// Lock the arm into collaborative mode: leaving it (to automatic, manual,
	// etc.) is only permitted once the fence conditions are satisfied again.
	// Otherwise an open door during collaboration lets a switch back to
	// automatic override the speed limit and restore full speed.
	if c.mode == model.ModeCollaborative && mode != model.ModeCollaborative && !c.fence.CollaborativeExitAllowed() {
		return model.ErrFenceOpen
	}
	c.mode = mode
	c.speed = c.defaultSpeed(mode)
	_ = c.journal.WriteEvent(model.RecordEvent{Kind: "mode", Body: string(mode)})
	return nil
}

func (c *Controller) SetSpeed(speed float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.speed = speed
}

func (c *Controller) SafeSpeed(speed float64) float64 {
	if speed < 0 {
		return 0
	}
	if speed > 2.0 {
		return 2.0
	}
	return speed
}

func (c *Controller) ApplyState(mode model.RobotMode, speed float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.mode = mode
	c.speed = speed
}

func (c *Controller) ensureJoint(name string) *model.Joint {
	if joint, ok := c.joints[name]; ok {
		return joint
	}
	joint := &model.Joint{Name: name}
	c.joints[name] = joint
	return joint
}

func (c *Controller) EnableServo(name string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	joint := c.ensureJoint(name)
	if err := c.driver.Enable(name); err != nil {
		joint.Enabled = false
		c.alarm.ReportServoFailure(name)
		_ = c.journal.WriteEvent(model.RecordEvent{Kind: "servo", Body: "enable failed " + name})
		return model.ErrServoEnableFailed
	}
	joint.Enabled = true
	_ = c.journal.WriteEvent(model.RecordEvent{Kind: "servo", Body: "enabled " + name})
	return nil
}

func (c *Controller) EnableServos(names []string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	failed := []string{}
	for _, name := range names {
		joint := c.ensureJoint(name)
		if err := c.driver.Enable(name); err != nil {
			joint.Enabled = false
			failed = append(failed, name)
			continue
		}
		joint.Enabled = true
	}
	if len(failed) > 0 {
		for _, name := range failed {
			c.alarm.Isolate(name)
		}
		c.alarm.Raise(alarm.SeverityFatal, "partial servo enable failed")
		c.servoEnabled = false
		_ = c.journal.WriteEvent(model.RecordEvent{Kind: "servo", Body: "partial enable failed"})
		return model.ErrServoEnableFailed
	}
	c.servoEnabled = true
	_ = c.journal.WriteEvent(model.RecordEvent{Kind: "servo", Body: "all enabled"})
	return nil
}

func (c *Controller) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.mode = model.ModeStopped
	c.speed = 0
	c.servoEnabled = false
	_ = c.journal.WriteEvent(model.RecordEvent{Kind: "mode", Body: string(model.ModeStopped)})
}

func (c *Controller) Recover() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.mode = model.ModeRecovered
	c.speed = 0
	c.servoEnabled = false
	for _, joint := range c.joints {
		joint.Enabled = false
	}
	c.alarm.Recover()
	_ = c.journal.WriteEvent(model.RecordEvent{Kind: "mode", Body: string(model.ModeRecovered)})
}

func (c *Controller) RecordSnapshot(body string) (string, error) {
	name, err := c.journal.WriteSnapshot(body)
	if err != nil {
		return "", err
	}
	c.journal.CleanupTemp("snap-")
	return name, nil
}

func (c *Controller) RecordEvent(kind, body string) error {
	return c.journal.WriteEvent(model.RecordEvent{Kind: kind, Body: body})
}

func (c *Controller) TakeSnapshot() model.RobotStatus {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.snapshot = c.statusLocked()
	return c.snapshot
}

func (c *Controller) Restore() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.mode = c.snapshot.Mode
	c.speed = c.snapshot.Speed
	c.servoEnabled = c.snapshot.ServoEnabled
}


