package session

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestWrapRowsBreaksAtSpaces(t *testing.T) {
	line := "--api-base string override the API base URL (default: $QUILLINK_API_BASE)"
	rows, cont, _ := wrapRows([]string{line}, 30)
	for i, r := range rows {
		if ansi.StringWidth(r) > 30 {
			t.Fatalf("row %d is wider than the pane: %q", i, r)
		}
		if i > 0 && !cont[i] {
			t.Fatalf("row %d isn't marked as carrying on the line", i)
		}
	}
	if strings.Join(rows, "") != line {
		t.Fatalf("the rows don't put the line back together: %q", rows)
	}
	for _, r := range rows[:len(rows)-1] {
		if !strings.HasSuffix(r, " ") {
			t.Fatalf("a word was cut in two: %q", rows)
		}
	}
}

func TestWrapRowsCutsALongWord(t *testing.T) {
	line := strings.Repeat("x", 25) + " end"
	rows, _, _ := wrapRows([]string{line}, 10)
	if rows[0] != strings.Repeat("x", 10) || strings.Join(rows, "") != line {
		t.Fatalf("got %q", rows)
	}
}

func TestWrapRowsKeepsColour(t *testing.T) {
	line := "\x1b[32m" + strings.Repeat("word ", 10) + "\x1b[m"
	rows, _, _ := wrapRows([]string{line}, 12)
	if ansi.Strip(strings.Join(rows, "")) != ansi.Strip(line) {
		t.Fatalf("got %q", rows)
	}
	for _, r := range rows {
		if !strings.Contains(r, "\x1b[32m") {
			t.Fatalf("a row lost its colour: %q", r)
		}
	}
}
