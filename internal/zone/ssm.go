package zone

import (
	"math"

	"cobotsafe/internal/model"
)

func (m *Monitor) ProtectiveStopDistance(reactionTime, approachSpeed float64) float64 {
	const deceleration = 0.8
	return approachSpeed*reactionTime + math.Pow(approachSpeed, 2)/(2*deceleration)
}

func (m *Monitor) SeparationDistance(reactionTime, approachSpeed, robotSpeed float64) float64 {
	const braking = 1.2
	return approachSpeed*reactionTime + (robotSpeed+approachSpeed)*reactionTime + math.Pow(approachSpeed, 2)/(2*braking)
}

func (m *Monitor) RequiresStop(id string, distance, reactionTime, approachSpeed float64) bool {
	zone, ok := m.Zone(id)
	if !ok {
		return true
	}
	if zone.State != model.ZoneActive {
		return false
	}
	stop := m.ProtectiveStopDistance(reactionTime, approachSpeed)
	return distance <= stop+zone.MinDistance
}
