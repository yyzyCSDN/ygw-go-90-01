package main

import (
	"encoding/json"
	"net/http"
	"time"

	"cobotsafe/internal/alarm"
	"cobotsafe/internal/force"
	"cobotsafe/internal/model"
	"cobotsafe/internal/robot"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func (s *service) handleMode(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Mode model.RobotMode `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if err := s.robot.SetMode(body.Mode); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"mode": body.Mode})
}

func (s *service) handleEnable(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Joints []string `json:"joints"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if err := s.robot.EnableServos(body.Joints); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"enabled": true})
}

func (s *service) handleRobot(w http.ResponseWriter, r *http.Request) {
	status := s.robot.Status()
	writeJSON(w, http.StatusOK, map[string]any{
		"status": status,
		"joints": s.robot.JointNames(),
		"faults": s.robot.FaultyJoints(s.detector.Limit()),
	})
}

func (s *service) handleZones(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"zones":  s.zones.Report(),
		"active": s.zones.ActiveCount(),
	})
}

func (s *service) handleEnter(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Zone     string  `json:"zone"`
		Distance float64 `json:"distance"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if err := s.zones.Enter(body.Zone, body.Distance); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entered": true})
}

func (s *service) handleToolChange(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ToolID string `json:"tool_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if err := s.changer.Change(body.ToolID); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"changed": true})
}

func (s *service) handleEStop(w http.ResponseWriter, r *http.Request) {
	s.estop.Press()
	s.fence.CloseDoor("main")
	s.alarm.Raise(alarm.SeverityFatal, "emergency stop pressed")
	s.robot.Stop()
	writeJSON(w, http.StatusOK, map[string]any{"stopped": true})
}

func (s *service) handleEStopReset(w http.ResponseWriter, r *http.Request) {
	s.estop.Reset()
	s.fence.OpenDoor("main")
	s.robot.Recover()
	s.alarm.Recover()
	_ = s.alarm.WritebackState()
	writeJSON(w, http.StatusOK, map[string]any{"recovered": true})
}

func (s *service) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"mode":   s.robot.Mode(),
		"speed":  s.robot.Speed(),
		"estop":  s.estop.IsStopped(),
		"events": s.journal.EventCount(),
		"fatal":  s.alarm.HasFatal(),
	})
}

func (s *service) handleForce(w http.ResponseWriter, r *http.Request) {
	reading := s.detector.Latest()
	writeJSON(w, http.StatusOK, map[string]any{
		"torque":   reading.Torque,
		"limit":    s.detector.Limit(),
		"revision": s.detector.Revision(),
		"average":  s.history.MovingAverage(16),
		"len":      s.history.Len(),
	})
}

func (s *service) handleTelemetry(w http.ResponseWriter, r *http.Request) {
	var body model.SensorReading
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	s.applyTelemetry(body)
	writeJSON(w, http.StatusOK, map[string]any{"applied": true})
}

func (s *service) handleAlarm(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"entries":  s.alarm.Entries(),
		"fatal":    s.alarm.Count(alarm.SeverityFatal),
		"highest":  s.alarm.HighestSeverity(),
		"isolated": s.alarm.IsolatedNames(),
	})
}

func (s *service) handleRecord(w http.ResponseWriter, r *http.Request) {
	events, _ := s.journal.ReadEvents()
	writeJSON(w, http.StatusOK, map[string]any{
		"count":  len(events),
		"events": events,
	})
}

func (s *service) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	name, err := s.robot.RecordSnapshot(string(s.robot.Status().Mode))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"snapshot": name})
}

func (s *service) handleTool(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"state":   s.changer.State(),
		"current": s.changer.Current(),
		"locked":  s.changer.Locked(),
	})
}

func (s *service) handleEStopState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"stopped": s.estop.IsStopped(),
		"buttons": s.estop.ButtonStates(),
		"pressed": s.estop.AnyPressed(),
	})
}

func (s *service) handleTrajectory(w http.ResponseWriter, r *http.Request) {
	var body robot.Waypoint
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	s.traj.Append(body)
	writeJSON(w, http.StatusOK, map[string]any{"total": s.traj.Total(), "remaining": s.traj.Remaining()})
}

func (s *service) handleRotate(w http.ResponseWriter, r *http.Request) {
	if err := s.journal.Rotate(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	removed, _ := s.journal.Retention(8)
	ok, _ := s.journal.Verify()
	writeJSON(w, http.StatusOK, map[string]any{"rotated": true, "removed": removed, "verify": ok, "size": s.journal.Size()})
}

func (s *service) handleSSM(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"protective": s.zones.ProtectiveStopDistance(0.3, 1.0),
		"separation": s.zones.SeparationDistance(0.3, 1.0, 0.5),
		"stop_A":     s.zones.RequiresStop("A", 1.0, 0.3, 1.0),
	})
}

func (s *service) handleEnergy(w http.ResponseWriter, r *http.Request) {
	policy := force.PowerLimit{Mass: 8, MaxEnergy: 12}
	writeJSON(w, http.StatusOK, map[string]any{
		"allowed_speed": policy.AllowedSpeed(),
		"force":         s.detector.ForceFromTorque(64, 0.8),
		"within_budget": s.detector.WithinEnergyBudget(64, 0.8, 8),
	})
}

func (s *service) handleEscalation(w http.ResponseWriter, r *http.Request) {
	policy := alarm.DefaultPolicy()
	writeJSON(w, http.StatusOK, map[string]any{
		"level":    s.alarm.EscalationLevel(policy),
		"ack":      s.alarm.ShouldAcknowledge(time.Minute),
		"isolated": s.alarm.IsolatedNames(),
	})
}

func (s *service) handleExport(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	data, err := s.journal.ExportJSON(kind)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(data)
}

func (s *service) handleLimits(w http.ResponseWriter, r *http.Request) {
	digest, _ := s.journal.Integrity()
	writeJSON(w, http.StatusOK, map[string]any{
		"limits":     s.limits.Names(),
		"violations": s.robot.ReportLimits(s.limits),
		"profile":    s.robot.ModeSpeedProfile(),
		"counts":     s.journal.KindCounts(),
		"last":       s.lastEvent(),
		"digest":     digest,
		"checksum":   s.journal.ChecksumOf("mode"),
	})
}

func (s *service) lastEvent() any {
	event, ok := s.journal.LastEvent()
	if !ok {
		return nil
	}
	return event
}

func (s *service) handleDiagnostics(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"diagnostics": s.robot.Diagnostics(s.detector.Limit()),
		"operational": s.robot.Operational(),
		"degraded":    s.robot.Degraded(s.detector.Limit()),
	})
}
