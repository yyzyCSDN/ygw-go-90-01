package record

import (
	"strings"
	"testing"
)

func TestSnapshotTempCleanedUp(t *testing.T) {
	j := NewJournal(t.TempDir())
	defer j.Close()
	_, err := j.WriteSnapshot("payload")
	if err != nil {
		t.Fatalf("write snapshot: %v", err)
	}
	for _, name := range j.TempFiles("snap-") {
		if strings.HasSuffix(name, ".tmp") {
			t.Fatalf("leftover temp file %s", name)
		}
	}
}
