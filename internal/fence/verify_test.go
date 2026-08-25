package fence

import "testing"

func TestCollaborativeModeExcludesFence(t *testing.T) {
	f := NewInterlock()
	f.RegisterDoor("main")
	f.SetDoor("main", DoorOpen)
	if f.CollaborativeExitAllowed() {
		t.Fatalf("collaborative exit should be disallowed while fence door is open")
	}
	f.SetDoor("main", DoorClosed)
	if !f.CollaborativeExitAllowed() {
		t.Fatalf("collaborative exit should be allowed while fence door is closed")
	}
}
