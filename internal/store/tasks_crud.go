package store

import (
	"sort"
	"strings"
	"time"
)

type TaskFilter struct {
	Status    string
	Priority  string
	DueBefore string
	Query     string
}

func (s *TaskStore) Create(t Task) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	if t.ID == "" {
		t.ID = newID("tsk_")
	}
	if t.Status == "" {
		t.Status = "open"
	}
	if t.Priority == "" {
		t.Priority = "medium"
	}
	t.CreatedAt = now
	t.UpdatedAt = now
	s.items[t.ID] = t
	return t, s.persistLocked()
}

func (s *TaskStore) Get(id string) (Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.items[id]
	if !ok {
		return Task{}, ErrNotFound
	}
	return t, nil
}

func (s *TaskStore) List(f TaskFilter) []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	q := strings.ToLower(strings.TrimSpace(f.Query))
	out := make([]Task, 0, len(s.items))
	for _, t := range s.items {
		if f.Status != "" && !strings.EqualFold(t.Status, f.Status) {
			continue
		}
		if f.Priority != "" && !strings.EqualFold(t.Priority, f.Priority) {
			continue
		}
		if f.DueBefore != "" && (t.DueDate == "" || t.DueDate > f.DueBefore) {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(t.Title+" "+t.Owner), q) {
			continue
		}
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out
}

func (s *TaskStore) Update(id string, fn func(*Task)) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.items[id]
	if !ok {
		return Task{}, ErrNotFound
	}
	fn(&t)
	t.UpdatedAt = time.Now().UTC()
	s.items[id] = t
	return t, s.persistLocked()
}

func (s *TaskStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return ErrNotFound
	}
	delete(s.items, id)
	return s.persistLocked()
}

func (s *TaskStore) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.items)
}
