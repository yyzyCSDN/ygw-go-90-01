package record

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"cobotsafe/internal/model"
)

func (j *Journal) ReadEvents() ([]model.RecordEvent, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if err := j.ensureDir(); err != nil {
		return nil, err
	}
	path := filepath.Join(j.dir, "run.log")
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []model.RecordEvent{}, nil
		}
		return nil, err
	}
	defer f.Close()
	var events []model.RecordEvent
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		event := parseEventLine(line)
		events = append(events, event)
	}
	return events, scanner.Err()
}

func parseEventLine(line string) model.RecordEvent {
	parts := strings.SplitN(line, " ", 2)
	if len(parts) != 2 {
		return model.RecordEvent{Kind: "unknown", Body: line}
	}
	return model.RecordEvent{Kind: parts[0], Body: parts[1]}
}

func (j *Journal) QueryEvents(kind string) ([]model.RecordEvent, error) {
	events, err := j.ReadEvents()
	if err != nil {
		return nil, err
	}
	var out []model.RecordEvent
	for _, event := range events {
		if kind == "" || event.Kind == kind {
			out = append(out, event)
		}
	}
	return out, nil
}

func (j *Journal) EventCount() int {
	events, _ := j.ReadEvents()
	return len(events)
}
