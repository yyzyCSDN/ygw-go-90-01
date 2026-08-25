package robot

import (
)

type Waypoint struct {
	X float64
	Y float64
	Z float64
}

type Trajectory struct {
	mu        chan struct{}
	waypoints []Waypoint
	index     int
}

func NewTrajectory() *Trajectory {
	return &Trajectory{mu: make(chan struct{}, 1)}
}

func (t *Trajectory) Append(w Waypoint) {
	t.mu <- struct{}{}
	t.waypoints = append(t.waypoints, w)
	<-t.mu
}



func (t *Trajectory) Remaining() int {
	t.mu <- struct{}{}
	defer func() { <-t.mu }()
	return len(t.waypoints) - t.index
}

func (t *Trajectory) Reset() {
	t.mu <- struct{}{}
	t.index = 0
	<-t.mu
}

func (t *Trajectory) Total() int {
	t.mu <- struct{}{}
	defer func() { <-t.mu }()
	return len(t.waypoints)
}


