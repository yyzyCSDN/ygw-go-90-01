package record

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"cobotsafe/internal/model"
)

type Journal struct {
	mu      sync.Mutex
	dir     string
	current *os.File
}

func NewJournal(dir string) *Journal {
	return &Journal{dir: dir}
}

func (j *Journal) ensureDir() error {
	return os.MkdirAll(j.dir, 0o755)
}

func (j *Journal) open() error {
	if j.current != nil {
		return nil
	}
	if err := j.ensureDir(); err != nil {
		return err
	}
	path := filepath.Join(j.dir, "run.log")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	j.current = f
	return nil
}

func (j *Journal) WriteEvent(event model.RecordEvent) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if err := j.open(); err != nil {
		return err
	}
	line := fmt.Sprintf("%s %s\n", event.Kind, event.Body)
	_, err := j.current.Write([]byte(line))
	return err
}

func (j *Journal) Close() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.current == nil {
		return nil
	}
	err := j.current.Close()
	j.current = nil
	return err
}





func (j *Journal) TempFiles(prefix string) []string {
	j.mu.Lock()
	defer j.mu.Unlock()
	entries, _ := os.ReadDir(j.dir)
	var temps []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if len(prefix) > 0 && len(entry.Name()) >= len(prefix) && entry.Name()[:len(prefix)] == prefix {
			temps = append(temps, entry.Name())
		}
	}
	sort.Strings(temps)
	return temps
}

func (j *Journal) CleanupTemp(prefix string) int {
	j.mu.Lock()
	defer j.mu.Unlock()
	entries, _ := os.ReadDir(j.dir)
	removed := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !strings.HasSuffix(entry.Name(), ".tmp") {
			continue
		}
		if len(prefix) > 0 && !strings.HasPrefix(entry.Name(), prefix) {
			continue
		}
		_ = os.Remove(filepath.Join(j.dir, entry.Name()))
		removed++
	}
	return removed
}
