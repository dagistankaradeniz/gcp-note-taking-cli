package client

import (
	"strings"
	"testing"
)

func TestLockedFolderErrorSaysWhatToDo(t *testing.T) {
	err := &APIError{Status: 423, Title: "Locked", Detail: "folder_locked"}
	if got := err.Error(); !strings.Contains(got, "locked folder") || strings.Contains(got, "folder_locked") {
		t.Fatalf("got %q", got)
	}
	other := &APIError{Status: 404, Title: "Not Found", Detail: "Note not found"}
	if got := other.Error(); got != "Not Found: Note not found" {
		t.Fatalf("other errors unchanged, got %q", got)
	}
}
