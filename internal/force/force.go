package force

import (
	"sync"

	"cobotsafe/internal/model"
)

type Detector struct {
	mu       sync.RWMutex
	reading  model.SensorReading
	limit    float64
	revision uint64
}

func NewDetector(limit float64) *Detector {
	return &Detector{limit: limit}
}

func (d *Detector) Telemetry(r model.SensorReading) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.reading = r
	d.revision++
}

func (d *Detector) Latest() model.SensorReading {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.reading
}

func (d *Detector) Revision() uint64 {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.revision
}

func (d *Detector) Limit() float64 {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.limit
}



func (d *Detector) Exceeds(r model.SensorReading) bool {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return r.Torque > d.limit
}
