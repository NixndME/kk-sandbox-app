package notes

// All returns every stored note newest first.
func (s *Store) All() []Note {
	return s.List(Filter{})
}
