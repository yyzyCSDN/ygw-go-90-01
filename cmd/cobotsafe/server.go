package main

import (
	"net/http"
)

func (s *service) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("POST /api/v1/mode", s.handleMode)
	mux.HandleFunc("POST /api/v1/servos/enable", s.handleEnable)
	mux.HandleFunc("GET /api/v1/robot", s.handleRobot)
	mux.HandleFunc("GET /api/v1/zones", s.handleZones)
	mux.HandleFunc("POST /api/v1/zones/enter", s.handleEnter)
	mux.HandleFunc("POST /api/v1/tool/change", s.handleToolChange)
	mux.HandleFunc("GET /api/v1/tool", s.handleTool)
	mux.HandleFunc("GET /api/v1/force", s.handleForce)
	mux.HandleFunc("POST /api/v1/force/telemetry", s.handleTelemetry)
	mux.HandleFunc("GET /api/v1/alarm", s.handleAlarm)
	mux.HandleFunc("GET /api/v1/record", s.handleRecord)
	mux.HandleFunc("POST /api/v1/record/snapshot", s.handleSnapshot)
	mux.HandleFunc("POST /api/v1/estop", s.handleEStop)
	mux.HandleFunc("POST /api/v1/estop/reset", s.handleEStopReset)
	mux.HandleFunc("GET /api/v1/estop", s.handleEStopState)
	mux.HandleFunc("POST /api/v1/trajectory/waypoint", s.handleTrajectory)
	mux.HandleFunc("POST /api/v1/record/rotate", s.handleRotate)
	mux.HandleFunc("GET /api/v1/zone/ssm", s.handleSSM)
	mux.HandleFunc("GET /api/v1/force/energy", s.handleEnergy)
	mux.HandleFunc("GET /api/v1/alarm/escalation", s.handleEscalation)
	mux.HandleFunc("GET /api/v1/record/export", s.handleExport)
	mux.HandleFunc("GET /api/v1/robot/limits", s.handleLimits)
	mux.HandleFunc("GET /api/v1/robot/diagnostics", s.handleDiagnostics)
	mux.HandleFunc("GET /healthz", s.handleHealth)
	return mux
}

func (s *service) handleIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/console.html")
}
