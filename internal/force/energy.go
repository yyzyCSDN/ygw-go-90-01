package force

import (
	"math"
)

type PowerLimit struct {
	Mass      float64
	MaxEnergy float64
}

func (p PowerLimit) SpeedForEnergy(energy float64) float64 {
	if p.Mass <= 0 {
		return 0
	}
	return math.Sqrt(2 * energy / p.Mass)
}

func (p PowerLimit) AllowedSpeed() float64 {
	return p.SpeedForEnergy(p.MaxEnergy)
}

func (d *Detector) ForceFromTorque(torque, leverArm float64) float64 {
	if leverArm <= 0 {
		return 0
	}
	return torque / leverArm
}

func (d *Detector) WithinEnergyBudget(torque, leverArm, mass float64) bool {
	force := d.ForceFromTorque(torque, leverArm)
	energy := 0.5 * force * leverArm
	return energy <= d.Limit()
}
