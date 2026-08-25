package model

type RobotMode string

const (
	ModeManual        RobotMode = "manual"
	ModeAutomatic     RobotMode = "automatic"
	ModeCollaborative RobotMode = "collaborative"
	ModeStopped       RobotMode = "stopped"
	ModeRecovered     RobotMode = "recovered"
)

type ZoneState string

const (
	ZoneMonitored ZoneState = "monitored"
	ZoneActive    ZoneState = "active"
	ZoneBreached  ZoneState = "breached"
	ZoneRecovered ZoneState = "recovered"
)

type ToolState string

const (
	ToolAbsent   ToolState = "absent"
	ToolEngaged  ToolState = "engaged"
	ToolLocked   ToolState = "locked"
	ToolReleased ToolState = "released"
)

type Joint struct {
	Name    string
	Enabled bool
	Torque  float64
}

type Zone struct {
	ID         string
	State      ZoneState
	MinDistance float64
	SpeedLimit float64
}

type RobotStatus struct {
	Mode         RobotMode
	Speed        float64
	ServoEnabled bool
	Joints       []Joint
}

type SensorReading struct {
	ZoneID   string
	Distance float64
	Torque   float64
	OK       bool
}

type RecordEvent struct {
	Kind string
	Body string
}
