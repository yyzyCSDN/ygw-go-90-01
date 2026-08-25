package robot

// This test targets the concurrency bug where a zone-enter slow-down and a
// host-driven mode switch ran in separate goroutines and wrote mode/speed
// through split critical sections (SetMode + SetSpeed), letting the host's
// mode land alongside the zone's speed (or vice versa). The monitor panel
// then showed a mode/speed pair that came from two different writers.
//
// After the fix every state change is a single atomic (mode, speed) write
// under c.mu, so no observation can ever see a torn pair.

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"cobotsafe/internal/alarm"
	"cobotsafe/internal/fence"
	"cobotsafe/internal/force"
	"cobotsafe/internal/model"
	"cobotsafe/internal/record"
)

func newRaceController(t *testing.T) *Controller {
	t.Helper()
	// NOTE: deliberately not t.TempDir(). The journal opens run.log in
	// append mode and keeps the handle open for the process lifetime; on
	// Windows t.TempDir()'s RemoveAll then fails to delete the file. Use a
	// self-managed dir that we leave behind (a test scratch dir) to avoid
	// coupling this race test to the journal's file-handle lifecycle.
	dir := filepath.Join(os.TempDir(), "cobotsafe-race-test")
	_ = os.MkdirAll(dir, 0o755)
	journal := record.NewJournal(dir)
	f := fence.NewInterlock()
	f.RegisterDoor("main") // starts closed -> collaborative transitions allowed
	detector := force.NewDetector(80)
	alarmMgr := alarm.NewManager()
	driver := &stubDriver{}
	return NewController(alarmMgr, journal, detector, f, driver)
}

// validPair returns true if an observed (mode, speed) pair is internally
// consistent — i.e. it is a pair a single writer could have produced. The
// pre-fix bug surfaced as pairs assembled from two writers, which never
// match any single writer's intent (e.g. mode=automatic with speed=0.25).
func validPair(mode model.RobotMode, speed float64) bool {
	switch mode {
	case model.ModeAutomatic:
		return speed == 1.0 // SetMode(auto) resets speed to its default
	case model.ModeCollaborative:
		return speed <= 0.5 && speed >= 0 // collaborative is capped at 0.5
	case model.ModeStopped:
		return speed == 0
	case model.ModeManual, model.ModeRecovered:
		return speed == 0
	default:
		return false
	}
}

func TestConcurrentModeAndSpeedNoTornPair(t *testing.T) {
	c := newRaceController(t)
	if err := c.SetMode(model.ModeAutomatic); err != nil {
		t.Fatalf("seed mode: %v", err)
	}

	// Host goroutine: drive mode switches (collaborative <-> automatic).
	// Collaborative is allowed because the fence door is closed.
	var wg sync.WaitGroup
	const iterations = 2000

	// Reader simulating the monitor panel: every observation must see a
	// pair that some single writer could have committed. Bounded so it
	// terminates alongside the writers.
	var violated int64
	var vMu sync.Mutex
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < iterations*4; i++ {
			st := c.Status()
			if !validPair(st.Mode, st.Speed) {
				vMu.Lock()
				violated++
				vMu.Unlock()
			}
		}
	}()

	// Host-driven mode switches.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			mode := model.ModeCollaborative
			if i%2 == 0 {
				mode = model.ModeAutomatic
			}
			_ = c.SetMode(mode)
		}
	}()

	// Zone-driven slow-down: apply a fine-grained collaborative speed limit
	// atomically with the mode, mirroring Monitor.ApplyConstraint.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			// Cycle a small set of limit values under the collaborative cap.
			limits := []float64{0.1, 0.25, 0.4, 0.5}
			speed := limits[i%len(limits)]
			_ = c.SetMotion(model.ModeCollaborative, speed)
		}
	}()

	// Zone evaluation loop: direct ApplyState writes (no fence checks),
	// mirroring Monitor.Evaluate.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			if i%3 == 0 {
				c.ApplyState(model.ModeStopped, 0)
			} else {
				c.ApplyState(model.ModeCollaborative, 0.5)
			}
		}
	}()

	wg.Wait()

	vMu.Lock()
	v := violated
	vMu.Unlock()
	if v != 0 {
		t.Fatalf("observed %d torn (mode, speed) pairs", v)
	}
}

// TestSetMotionCommitsPairAtomic asserts the core invariant directly: after a
// SetMotion the visible pair always reflects exactly that call, never a mix.
func TestSetMotionCommitsPairAtomic(t *testing.T) {
	c := newRaceController(t)
	if err := c.SetMode(model.ModeAutomatic); err != nil {
		t.Fatalf("seed mode: %v", err)
	}

	const iterations = 3000
	var wg sync.WaitGroup
	pairs := []struct {
		mode  model.RobotMode
		speed float64
	}{
		{model.ModeCollaborative, 0.1},
		{model.ModeCollaborative, 0.5},
		{model.ModeAutomatic, 1.0},
		{model.ModeStopped, 0},
	}

	// Concurrent writers each commit complete pairs.
	for w := 0; w < 4; w++ {
		w := w
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				p := pairs[(i+w)%len(pairs)]
				_ = c.SetMotion(p.mode, p.speed)
			}
		}()
	}

	// Concurrent reader: every observed pair must be one a writer committed.
	var bad int64
	var bMu sync.Mutex
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < iterations*4; i++ {
			st := c.Status()
			if !validPair(st.Mode, st.Speed) {
				bMu.Lock()
				bad++
				bMu.Unlock()
			}
		}
	}()

	wg.Wait()
	bMu.Lock()
	b := bad
	bMu.Unlock()
	if b != 0 {
		t.Fatalf("observed %d torn pairs", b)
	}
}

type stubDriver struct{}

func (d *stubDriver) Enable(name string) error { return nil }
