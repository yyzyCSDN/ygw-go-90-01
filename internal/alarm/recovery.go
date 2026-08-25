package alarm

import (
	"sort"
	"time"
)

type Entry struct {
	Severity Severity
	Message  string
	At       time.Time
}

func (a *Manager) Entries() []Entry {
	a.mu.RLock()
	defer a.mu.RUnlock()
	out := make([]Entry, 0, len(a.events))
	for _, event := range a.events {
		out = append(out, Entry{Severity: event.Severity, Message: event.Message})
	}
	return out
}

func (a *Manager) Count(severity Severity) int {
	a.mu.RLock()
	defer a.mu.RUnlock()
	count := 0
	for _, event := range a.events {
		if event.Severity == severity {
			count++
		}
	}
	return count
}

func (a *Manager) HighestSeverity() Severity {
	a.mu.RLock()
	defer a.mu.RUnlock()
	highest := SeverityInfo
	for _, event := range a.events {
		if event.Severity == SeverityFatal {
			return SeverityFatal
		}
		if event.Severity == SeverityWarn && highest == SeverityInfo {
			highest = SeverityWarn
		}
	}
	return highest
}

func (a *Manager) IsolatedNames() []string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	names := make([]string, 0, len(a.isolated))
	for name := range a.isolated {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
