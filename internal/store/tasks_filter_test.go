package store

import "testing"

func TestTaskStoreFilterByStatusPriorityAndDueDate(t *testing.T) {
	st, _ := NewTaskStore("")
	_, _ = st.Create(Task{Title: "High urgent", Status: "open", Priority: "high", DueDate: "2026-12-20"})
	_, _ = st.Create(Task{Title: "Low later", Status: "done", Priority: "low", DueDate: "2027-02-01"})

	high := st.List(TaskFilter{Status: "open", Priority: "high", DueBefore: "2026-12-25"})
	if len(high) != 1 || high[0].Title != "High urgent" {
		t.Fatalf("unexpected filtered tasks: %+v", high)
	}
}
