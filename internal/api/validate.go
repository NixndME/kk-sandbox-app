package api

import "time"

func validDueDate(s string) bool {
	if s == "" {
		return true
	}
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

func validPriority(s string) bool {
	return s == "" || s == "low" || s == "medium" || s == "high"
}

func validStatus(s string) bool {
	return s == "" || s == "open" || s == "in_progress" || s == "done"
}
