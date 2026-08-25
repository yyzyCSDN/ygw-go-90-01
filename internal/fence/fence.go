package fence

import (
	"sync"

)

type DoorState string

const (
	DoorOpen   DoorState = "open"
	DoorClosed DoorState = "closed"
)

type Interlock struct {
	mu    sync.RWMutex
	doors map[string]DoorState
}

func NewInterlock() *Interlock {
	return &Interlock{doors: map[string]DoorState{}}
}

func (f *Interlock) RegisterDoor(id string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.doors[id] = DoorClosed
}

func (f *Interlock) SetDoor(id string, state DoorState) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.doors[id] = state
}



func (f *Interlock) AllClosed() bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	for _, state := range f.doors {
		if state != DoorClosed {
			return false
		}
	}
	return true
}





// CollaborativeExitAllowed reports whether the fence conditions are met so
// that the arm may leave collaborative mode. While a door is open the arm is
// locked into collaborative mode: the speed limit must stay in effect until
// every door is confirmed closed again.
func (f *Interlock) CollaborativeExitAllowed() bool {
	return f.AllClosed()
}

func (f *Interlock) ConfirmAllDoorsClosed() bool {
	return f.AllClosed()
}
