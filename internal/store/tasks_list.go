package store

// All returns every stored task without filters.
func (s *TaskStore) All() []Task {
	return s.List(TaskFilter{})
}
