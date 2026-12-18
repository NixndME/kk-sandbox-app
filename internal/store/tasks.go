package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

var ErrNotFound = errors.New("not found")

// TaskStore is a concurrency-safe task repository with optional atomic file persistence.
type TaskStore struct {
	mu    sync.RWMutex
	path  string
	items map[string]Task
}

func NewTaskStore(filePath string) (*TaskStore, error) {
	s := &TaskStore{path: filePath, items: map[string]Task{}}
	if filePath != "" {
		b, err := os.ReadFile(filePath)
		if err == nil && len(b) > 0 {
			var list []Task
			if err := json.Unmarshal(b, &list); err != nil {
				return nil, err
			}
			for _, t := range list {
				s.items[t.ID] = t
			}
		} else if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}
	return s, nil
}

func newID(prefix string) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return prefix + hex.EncodeToString(b)
}

func (s *TaskStore) persistLocked() error {
	if s.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o750); err != nil {
		return err
	}
	list := make([]Task, 0, len(s.items))
	for _, t := range s.items {
		list = append(list, t)
	}
	b, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
