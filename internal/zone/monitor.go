package zone

import (
	"sort"

	"cobotsafe/internal/model"
)

type ZoneReport struct {
	ID          string
	State       model.ZoneState
	SpeedLimit  float64
	MinDistance float64
}

func (m *Monitor) Report() []ZoneReport {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]ZoneReport, 0, len(m.zones))
	for _, zone := range m.zones {
		out = append(out, ZoneReport{
			ID:          zone.ID,
			State:       zone.State,
			SpeedLimit:  zone.SpeedLimit,
			MinDistance: zone.MinDistance,
		})
	}
	sort.Slice(out, func(i, k int) bool { return out[i].ID < out[k].ID })
	return out
}

func (m *Monitor) ActiveCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	for _, zone := range m.zones {
		if zone.State == model.ZoneActive {
			count++
		}
	}
	return count
}




