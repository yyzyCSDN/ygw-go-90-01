package tool

import (
	"context"
	"sync"

	"cobotsafe/internal/fence"
	"cobotsafe/internal/model"
)

type Changer struct {
	mu      sync.Mutex
	state   model.ToolState
	current string
	fence   *fence.Interlock
	confirm chan struct{}
}

func NewChanger(f *fence.Interlock) *Changer {
	return &Changer{
		state:   model.ToolAbsent,
		fence:   f,
		confirm: make(chan struct{}, 1),
	}
}

func (c *Changer) State() model.ToolState {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state
}

func (c *Changer) Current() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.current
}

func (c *Changer) Change(toolID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.fence.AllClosed() {
		return model.ErrFenceOpen
	}
	c.current = toolID
	c.state = model.ToolEngaged
	return nil
}

func (c *Changer) Release() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.state = model.ToolReleased
	if c.current != "" {
		c.current = ""
	}
}

func (c *Changer) Lock(ctx context.Context) error {
	c.mu.Lock()
	c.state = model.ToolLocked
	c.mu.Unlock()
	select {
	case <-ctx.Done():
		c.mu.Lock()
		c.state = model.ToolEngaged
		c.mu.Unlock()
		return model.ErrToolLockTimeout
	case <-c.confirm:
		return nil
	}
}
