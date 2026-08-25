package alarm

import (
	"sync"

	"cobotsafe/internal/model"
)

type Severity string

const (
	SeverityInfo  Severity = "info"
	SeverityWarn  Severity = "warn"
	SeverityFatal Severity = "fatal"
)

type Event struct {
	Severity Severity
	Message  string
}

type Manager struct {
	mu       sync.RWMutex
	events   []Event
	isolated map[string]bool
}

func NewManager() *Manager {
	return &Manager{isolated: map[string]bool{}}
}

func (a *Manager) Raise(severity Severity, message string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.events = append(a.events, Event{Severity: severity, Message: message})
}

func (a *Manager) Isolate(name string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.isolated[name] = true
}

// UnIsolate clears the isolation flag for a single joint so a successful retry
// of its servo enable restores the joint to a clean, non-isolated state.
func (a *Manager) UnIsolate(name string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.isolated, name)
}

func (a *Manager) Isolated(name string) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.isolated[name]
}



func (a *Manager) Events() []Event {
	a.mu.RLock()
	defer a.mu.RUnlock()
	out := make([]Event, len(a.events))
	copy(out, a.events)
	return out
}

func (a *Manager) HasFatal() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	for _, event := range a.events {
		if event.Severity == SeverityFatal {
			return true
		}
	}
	return false
}

func (a *Manager) Recover() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.events = nil
	a.isolated = map[string]bool{}
}

func (a *Manager) WritebackState() error {
	a.mu.RLock()
	defer a.mu.RUnlock()
	for _, event := range a.events {
		if event.Severity == SeverityFatal {
			return model.ErrStateWriteback
		}
	}
	return nil
}
