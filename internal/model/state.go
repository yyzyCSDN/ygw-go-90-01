package model

func IsRunningMode(mode RobotMode) bool {
	return mode == ModeAutomatic || mode == ModeCollaborative
}

func ValidRobotMode(mode RobotMode) bool {
	switch mode {
	case ModeManual, ModeAutomatic, ModeCollaborative, ModeStopped, ModeRecovered:
		return true
	default:
		return false
	}
}

