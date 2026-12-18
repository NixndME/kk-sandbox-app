package notes

import "testing"

func TestNoteUpdate(t *testing.T) {
	st := NewStore()
	n := st.Create(Note{Title: "Old", Body: "v1"})
	up, err := st.Update(n.ID, func(x *Note) { x.Title = "New"; x.Body = "v2" })
	if err != nil || up.Title != "New" || up.Body != "v2" {
		t.Fatalf("Update: %v %+v", err, up)
	}
}
