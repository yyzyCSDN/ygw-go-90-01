package main

import (
	"errors"

	"cobotsafe/internal/alarm"
	"cobotsafe/internal/eol"
	"cobotsafe/internal/fence"
	"cobotsafe/internal/force"
	"cobotsafe/internal/model"
	"cobotsafe/internal/record"
	"cobotsafe/internal/robot"
	"cobotsafe/internal/tool"
	"cobotsafe/internal/zone"
)

var errServoFault = errors.New("servo fault")

type service struct {
	robot    *robot.Controller
	zones    *zone.Monitor
	detector *force.Detector
	history  *force.History
	changer  *tool.Changer
	fence    *fence.Interlock
	journal  *record.Journal
	alarm    *alarm.Manager
	driver   *simulatedDriver
	estop    *eol.Chain
	traj     *robot.Trajectory
	limits   *robot.Limits
}

func newService(dir string) *service {
	alarmMgr := alarm.NewManager()
	journal := record.NewJournal(dir)
	detector := force.NewDetector(80)
	history := force.NewHistory(64)
	fenceMgr := fence.NewInterlock()
	fenceMgr.RegisterDoor("main")
	changer := tool.NewChanger(fenceMgr)
	driver := newSimulatedDriver()
	robotCtl := robot.NewController(alarmMgr, journal, detector, fenceMgr, driver)
	zoneMon := zone.NewMonitor(robotCtl, detector)
	trajectory := robot.NewTrajectory()
	limits := robot.NewLimits()
	limits.Set("j1", robot.JointLimit{MinTorque: -120, MaxTorque: 120, MaxSpeed: 2.0})
	limits.Set("j2", robot.JointLimit{MinTorque: -120, MaxTorque: 120, MaxSpeed: 2.0})
	estop := eol.NewChain(changer)
	estop.RegisterButton("panel")
	estop.RegisterButton("remote")
	zoneMon.AddZone("A", 1.5, 0.5)
	zoneMon.AddZone("B", 1.0, 0.25)
	return &service{
		robot:    robotCtl,
		zones:    zoneMon,
		detector: detector,
		history:  history,
		changer:  changer,
		fence:    fenceMgr,
		journal:  journal,
		alarm:    alarmMgr,
		driver:   driver,
		estop:    estop,
		traj:     trajectory,
		limits:   limits,
	}
}

func (s *service) applyTelemetry(r model.SensorReading) {
	s.detector.Telemetry(r)
	s.history.Push(r)
	s.zones.Evaluate()
}
