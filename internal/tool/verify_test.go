package tool

import (
	"testing"
	"time"

	"cobotsafe/internal/fence"
	"cobotsafe/internal/model"
)

func TestToolLockTimeoutRecovers(t *testing.T) {
	f := fence.NewInterlock()
	f.RegisterDoor("main")
	c := NewChanger(f)
	_ = c.Change("gripper")
	if err := c.LockWithTimeout(20 * time.Millisecond); err != model.ErrToolLockTimeout {
		t.Fatalf("expected timeout error, got %v", err)
	}
	if c.Locked() {
		t.Fatalf("tool should not remain locked after timeout")
	}
	if c.State() != model.ToolEngaged {
		t.Fatalf("tool state should reset to engaged, got %q", c.State())
	}
}
