package main

import "sync"

type simulatedDriver struct {
	mu      sync.Mutex
	failing map[string]bool
}

func newSimulatedDriver() *simulatedDriver {
	return &simulatedDriver{failing: map[string]bool{}}
}

func (d *simulatedDriver) Enable(name string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.failing[name] {
		return errServoFault
	}
	return nil
}
