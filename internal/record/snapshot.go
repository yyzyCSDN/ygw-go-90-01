package record

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/cespare/xxhash/v2"
)

func (j *Journal) WriteSnapshot(body string) (string, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if err := j.ensureDir(); err != nil {
		return "", err
	}
	hash := xxhash.Sum64String(body)
	tempName := fmt.Sprintf("snap-%d.tmp", hash)
	tempPath := filepath.Join(j.dir, tempName)
	f, err := os.Create(tempPath)
	if err != nil {
		return "", err
	}
	if _, err := f.WriteString(body); err != nil {
		_ = f.Close()
		_ = os.Remove(tempPath)
		return "", err
	}
	_ = f.Close()
	finalName := fmt.Sprintf("snap-%d.log", hash)
	finalPath := filepath.Join(j.dir, finalName)
	if err := os.Rename(tempPath, finalPath); err != nil {
		_ = os.Remove(tempPath)
		return "", err
	}
	return finalName, nil
}




