package robot

import (
	"cobotsafe/internal/model"
)

type Diagnostics struct {
	Mode       model.RobotMode
	Speed      float64
	ServoReady bool
	JointCount int
	FaultCount int
}

func (c *Controller) Diagnostics(limit float64) Diagnostics {
	status := c.Status()
	return Diagnostics{
		Mode:       status.Mode,
		Speed:      status.Speed,
		ServoReady: status.ServoEnabled,
		JointCount: len(status.Joints),
		FaultCount: len(c.FaultyJoints(limit)),
	}
}

func (c *Controller) Operational() bool {
	diag := c.Diagnostics(c.detector.Limit())
	return diag.ServoReady && diag.FaultCount == 0 && model.IsRunningMode(diag.Mode)
}

func (c *Controller) Degraded(limit float64) bool {
	return len(c.FaultyJoints(limit)) > 0
}
