package notes

import (
	"sort"
	"strings"
)

type Filter struct {
	Tag    string
	Query  string
	Limit  int
	Offset int
}

func (s *Store) List(f Filter) []Note {
	s.mu.RLock()
	defer s.mu.RUnlock()
	q := strings.ToLower(strings.TrimSpace(f.Query))
	tag := strings.ToLower(strings.TrimSpace(f.Tag))
	var out []Note
	for _, n := range s.items {
		if tag != "" && !hasTag(n.Tags, tag) {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(n.Title+" "+n.Body+" "+strings.Join(n.Tags, " ")), q) {
			continue
		}
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if f.Offset > 0 {
		if f.Offset >= len(out) {
			return []Note{}
		}
		out = out[f.Offset:]
	}
	if f.Limit > 0 && f.Limit < len(out) {
		out = out[:f.Limit]
	}
	return out
}

func hasTag(tags []string, want string) bool {
	for _, t := range tags {
		if strings.ToLower(strings.TrimSpace(t)) == want {
			return true
		}
	}
	return false
}
