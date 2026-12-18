package store

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestTaskStoreCRUDAndPersistence(t *testing.T) {
	p := filepath.Join(t.TempDir(), "tasks.json")
	st, err := NewTaskStore(p)
	if err != nil {
		t.Fatal(err)
	}
	created, err := st.Create(Task{Title: "Ship auth middleware", Priority: "high", DueDate: "2026-12-31"})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == "" || created.Status != "open" {
		t.Fatalf("unexpected task: %+v", created)
	}
	got, err := st.Get(created.ID)
	if err != nil || got.Title != created.Title {
		t.Fatalf("Get: %v %+v", err, got)
	}
	updated, err := st.Update(created.ID, func(tk *Task) { tk.Status = "done" })
	if err != nil || updated.Status != "done" {
		t.Fatalf("Update: %v %+v", err, updated)
	}

	// Reload from disk to verify atomic persistence
	st2, err := NewTaskStore(p)
	if err != nil {
		t.Fatal(err)
	}
	if st2.Count() != 1 {
		t.Fatalf("persisted count = %d, want 1", st2.Count())
	}
	if err := st2.Delete(created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st2.Get(created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
