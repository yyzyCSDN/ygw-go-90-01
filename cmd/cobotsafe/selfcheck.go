package main

import (
	"fmt"
	"time"

	"cobotsafe/internal/model"
)

func (s *service) selfCheck() error {
	if !s.fence.ConfirmAllDoorsClosed() {
		return fmt.Errorf("doors not closed")
	}
	if err := s.robot.SetMode(model.ModeAutomatic); err != nil {
		return fmt.Errorf("set mode: %w", err)
	}
	if err := s.robot.EnableServos([]string{"j1", "j2", "j3"}); err != nil {
		return fmt.Errorf("enable servos: %w", err)
	}
	if err := s.robot.EnableServo("j1"); err != nil {
		return fmt.Errorf("enable servo: %w", err)
	}
	if s.alarm.Isolated("j1") {
		return fmt.Errorf("joint isolated")
	}
	s.applyTelemetry(model.SensorReading{ZoneID: "A", Distance: 1.2, Torque: 42, OK: true})
	if err := s.zones.Enter("A", 1.2); err != nil {
		return fmt.Errorf("enter zone: %w", err)
	}
	s.robot.SetSpeed(0.4)
	if _, err := s.robot.RecordSnapshot("selfcheck"); err != nil {
		return fmt.Errorf("record snapshot: %w", err)
	}
	if len(s.journal.TempFiles("snap-")) == 0 {
		return fmt.Errorf("snapshot missing")
	}
	s.robot.TakeSnapshot()
	s.robot.Restore()
	s.robot.Stop()
	s.robot.Recover()
	if err := s.changer.LockWithTimeout(20 * time.Millisecond); err != model.ErrToolLockTimeout {
		return fmt.Errorf("tool lock timeout: %w", err)
	}
	return nil
}

func (s *service) runSelfCheck() {
	if err := s.selfCheck(); err != nil {
		panic(err)
	}
}
