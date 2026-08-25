package alarm

import (
	"time"
)

type Policy struct {
	InfoToWarn  int
	WarnToFatal int
}

func DefaultPolicy() Policy {
	return Policy{InfoToWarn: 3, WarnToFatal: 3}
}

func (a *Manager) EscalationLevel(policy Policy) Severity {
	warnings := a.Count(SeverityWarn)
	infos := a.Count(SeverityInfo)
	if warnings >= policy.WarnToFatal {
		return SeverityFatal
	}
	if infos >= policy.InfoToWarn {
		return SeverityWarn
	}
	return SeverityInfo
}

func (a *Manager) ShouldAcknowledge(within time.Duration) bool {
	return a.HasFatal() && within > 0
}
