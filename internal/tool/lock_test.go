package tool

import (
	"errors"
	"testing"
	"time"

	"cobotsafe/internal/fence"
	"cobotsafe/internal/model"
)

func newTestChanger() *Changer {
	f := fence.NewInterlock()
	f.RegisterDoor("main")
	return NewChanger(f)
}

// On timeout the state must roll back to the retryable (engaged) state,
// not remain stuck at "locked" — otherwise every later change reads as
// already-locked (Locked()==true) and the whole tool-change flow stalls.
func TestLockTimeoutRollsBackState(t *testing.T) {
	c := newTestChanger()
	if err := c.Change("t1"); err != nil {
		t.Fatalf("change: %v", err)
	}
	if got := c.State(); got != model.ToolEngaged {
		t.Fatalf("after change: state=%s want %s", got, model.ToolEngaged)
	}

	// No confirmation is ever delivered, so the lock must time out.
	if err := c.LockWithTimeout(10 * time.Millisecond); !errors.Is(err, model.ErrToolLockTimeout) {
		t.Fatalf("lock err=%v want %v", err, model.ErrToolLockTimeout)
	}

	// State must be retryable, not stuck at locked.
	if got := c.State(); got != model.ToolEngaged {
		t.Fatalf("after timeout: state=%s want %s (rollback failed)", got, model.ToolEngaged)
	}
	if c.Locked() {
		t.Fatalf("after timeout: locked=true, want false")
	}

	// A subsequent change must still be permitted, i.e. not short-circuited
	// by a stale "locked" state.
	if err := c.Change("t2"); err != nil {
		t.Fatalf("change after timeout: %v", err)
	}
}

// A second timeout after a rollback must keep rolling back (no state
// drift toward locked).
func TestLockTimeoutRollsBackTwice(t *testing.T) {
	c := newTestChanger()
	_ = c.Change("t1")

	for i := 0; i < 2; i++ {
		if err := c.LockWithTimeout(10 * time.Millisecond); !errors.Is(err, model.ErrToolLockTimeout) {
			t.Fatalf("lock[%d] err=%v want %v", i, err, model.ErrToolLockTimeout)
		}
		if got := c.State(); got != model.ToolEngaged {
			t.Fatalf("lock[%d] state=%s want %s", i, got, model.ToolEngaged)
		}
		if c.Locked() {
			t.Fatalf("lock[%d] locked=true, want false", i)
		}
	}
}
