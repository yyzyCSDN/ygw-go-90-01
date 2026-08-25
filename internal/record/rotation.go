package record

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/cespare/xxhash/v2"
)

func (j *Journal) Rotate() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.current != nil {
		if err := j.current.Close(); err != nil {
			return err
		}
		j.current = nil
	}
	if err := j.ensureDir(); err != nil {
		return err
	}
	path := filepath.Join(j.dir, "run.log")
	if _, err := os.Stat(path); err == nil {
		rotated := fmt.Sprintf("run-%d.log", xxhash.Sum64String(path))
		if err := os.Rename(path, filepath.Join(j.dir, rotated)); err != nil {
			return err
		}
	}
	return j.open()
}

func (j *Journal) Retention(maxFiles int) (int, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if err := j.ensureDir(); err != nil {
		return 0, err
	}
	entries, err := os.ReadDir(j.dir)
	if err != nil {
		return 0, err
	}
	var logs []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.HasPrefix(entry.Name(), "run-") && strings.HasSuffix(entry.Name(), ".log") {
			logs = append(logs, entry.Name())
		}
	}
	sort.Strings(logs)
	removed := 0
	for len(logs) > maxFiles {
		_ = os.Remove(filepath.Join(j.dir, logs[0]))
		logs = logs[1:]
		removed++
	}
	return removed, nil
}

func (j *Journal) Verify() (bool, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if err := j.ensureDir(); err != nil {
		return false, err
	}
	path := filepath.Join(j.dir, "run.log")
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	if len(data) == 0 {
		return true, nil
	}
	sum := xxhash.Sum64(data)
	return sum != 0, nil
}

func (j *Journal) Size() int64 {
	j.mu.Lock()
	defer j.mu.Unlock()
	if err := j.ensureDir(); err != nil {
		return 0
	}
	path := filepath.Join(j.dir, "run.log")
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return info.Size()
}
