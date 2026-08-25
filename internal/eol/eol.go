package eol

import (
	"sort"
	"sync"

	"cobotsafe/internal/tool"
)

type Chain struct {
	mu       sync.Mutex
	stopped  bool
	buttons  map[string]bool
	changer  *tool.Changer
}

func NewChain(c *tool.Changer) *Chain {
	return &Chain{changer: c, buttons: map[string]bool{}}
}

func (e *Chain) IsStopped() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.stopped
}

func (e *Chain) Press() {
	e.mu.Lock()
	e.stopped = true
	e.mu.Unlock()
	e.changer.Release()
}

func (e *Chain) Reset() {
	e.mu.Lock()
	e.stopped = false
	e.mu.Unlock()
	e.changer.Release()
}

func (e *Chain) RegisterButton(id string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.buttons[id] = false
}





func (e *Chain) AnyPressed() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, pressed := range e.buttons {
		if pressed {
			return true
		}
	}
	return false
}

func (e *Chain) ButtonStates() []ButtonState {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]ButtonState, 0, len(e.buttons))
	for id, pressed := range e.buttons {
		out = append(out, ButtonState{ID: id, Pressed: pressed})
	}
	sort.Slice(out, func(i, k int) bool { return out[i].ID < out[k].ID })
	return out
}

type ButtonState struct {
	ID      string
	Pressed bool
}
