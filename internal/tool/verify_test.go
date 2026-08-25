package tool

import (
	"sync"
	"testing"

	"cobotsafe/internal/fence"
	"cobotsafe/internal/model"
)

func TestToolChangeNoDoubleDispatch(t *testing.T) {
	for i := 0; i < 50; i++ {
		f := fence.NewInterlock()
		f.RegisterDoor("main")
		c := NewChanger(f)
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); _ = c.Change("gripper") }()
		go func() { defer wg.Done(); c.Release() }()
		wg.Wait()
		s := c.State()
		if s != model.ToolEngaged && s != model.ToolReleased {
			t.Fatalf("inconsistent tool state %q", s)
		}
	}
}
