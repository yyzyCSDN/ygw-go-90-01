package fence

import (
	"sort"
	"time"
)

type DoorEvent struct {
	DoorID string
	State  DoorState
	At     time.Time
}

func (f *Interlock) History() []DoorEvent {
	f.mu.RLock()
	defer f.mu.RUnlock()
	out := make([]DoorEvent, 0, len(f.doors))
	for id, state := range f.doors {
		out = append(out, DoorEvent{DoorID: id, State: state})
	}
	sort.Slice(out, func(i, k int) bool { return out[i].DoorID < out[k].DoorID })
	return out
}

func (f *Interlock) OpenDoor(id string) {
	f.SetDoor(id, DoorOpen)
}

func (f *Interlock) CloseDoor(id string) {
	f.SetDoor(id, DoorClosed)
}


