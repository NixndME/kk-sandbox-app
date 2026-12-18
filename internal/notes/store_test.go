package notes

import (
	"errors"
	"testing"
)

func TestNotesStoreCRUDAndTagFilter(t *testing.T) {
	st := NewStore()
	n1 := st.Create(Note{Title: "Deploy runbook", Body: "Use keykaav run --watch", Tags: []string{"ops", "security"}})
	st.Create(Note{Title: "API style", Body: "Always return JSON", Tags: []string{"api"}})

	ops := st.List(Filter{Tag: "ops"})
	if len(ops) != 1 || ops[0].ID != n1.ID {
		t.Fatalf("unexpected ops notes: %+v", ops)
	}
	if err := st.Delete(n1.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Get(n1.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
