package notes

func (s *Store) Update(id string, fn func(*Note)) (Note, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n, ok := s.items[id]
	if !ok {
		return Note{}, ErrNotFound
	}
	fn(&n)
	s.items[id] = n
	return n, nil
}
