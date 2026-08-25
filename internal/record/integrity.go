package record

import (
	"encoding/hex"

	"github.com/cespare/xxhash/v2"

	"cobotsafe/internal/model"
)

type Digest struct {
	Events int
	Sum    string
}

func (j *Journal) Integrity() (Digest, error) {
	events, err := j.ReadEvents()
	if err != nil {
		return Digest{}, err
	}
	hasher := xxhash.New()
	for _, event := range events {
		_, _ = hasher.WriteString(event.Kind)
		_, _ = hasher.WriteString("\x00")
		_, _ = hasher.WriteString(event.Body)
		_, _ = hasher.WriteString("\x00")
	}
	return Digest{Events: len(events), Sum: hex.EncodeToString(hasher.Sum(nil))}, nil
}

func EventChecksum(events []model.RecordEvent) string {
	hasher := xxhash.New()
	for _, event := range events {
		_, _ = hasher.WriteString(event.Kind)
		_, _ = hasher.WriteString(":")
		_, _ = hasher.WriteString(event.Body)
		_, _ = hasher.WriteString("\n")
	}
	return hex.EncodeToString(hasher.Sum(nil))
}

func (j *Journal) ChecksumOf(kind string) string {
	events, err := j.QueryEvents(kind)
	if err != nil {
		return ""
	}
	return EventChecksum(events)
}
