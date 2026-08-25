package record

import (
	"encoding/json"

	"cobotsafe/internal/model"
)

func (j *Journal) ExportJSON(kind string) ([]byte, error) {
	events, err := j.QueryEvents(kind)
	if err != nil {
		return nil, err
	}
	return json.Marshal(events)
}



func (j *Journal) KindCounts() map[string]int {
	events, _ := j.ReadEvents()
	counts := map[string]int{}
	for _, event := range events {
		counts[event.Kind]++
	}
	return counts
}

func (j *Journal) LastEvent() (model.RecordEvent, bool) {
	events, err := j.ReadEvents()
	if err != nil || len(events) == 0 {
		return model.RecordEvent{}, false
	}
	return events[len(events)-1], true
}
