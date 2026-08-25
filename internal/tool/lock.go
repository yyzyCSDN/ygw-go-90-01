package tool

import (
	"context"
	"time"

	"cobotsafe/internal/model"
)

func (c *Changer) LockWithTimeout(timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return c.Lock(ctx)
}

func (c *Changer) Locked() bool {
	return c.State() == model.ToolLocked
}


