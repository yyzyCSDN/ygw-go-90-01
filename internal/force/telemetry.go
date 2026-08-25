package force

import (
	"cobotsafe/internal/model"
)

type History struct {
	mu      chan struct{}
	samples []model.SensorReading
	limit   int
}

func NewHistory(limit int) *History {
	if limit <= 0 {
		limit = 64
	}
	return &History{mu: make(chan struct{}, 1), samples: []model.SensorReading{}, limit: limit}
}

func (h *History) Push(r model.SensorReading) {
	h.mu <- struct{}{}
	h.samples = append(h.samples, r)
	if len(h.samples) > h.limit {
		h.samples = h.samples[len(h.samples)-h.limit:]
	}
	<-h.mu
}

func (h *History) MovingAverage(window int) float64 {
	h.mu <- struct{}{}
	defer func() { <-h.mu }()
	if window <= 0 || len(h.samples) == 0 {
		return 0
	}
	if window > len(h.samples) {
		window = len(h.samples)
	}
	windowSamples := h.samples[len(h.samples)-window:]
	var sum float64
	for _, sample := range windowSamples {
		sum += sample.Torque
	}
	return sum / float64(len(windowSamples))
}



func (h *History) Len() int {
	h.mu <- struct{}{}
	defer func() { <-h.mu }()
	return len(h.samples)
}
