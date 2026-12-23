package session

import (
	"fmt"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// scrolled is how far one wheel-up event moves the pane from the bottom.
func scrolled(t *testing.T, h Host) int {
	t.Helper()
	m := start(session(t, h, 12), "note list")
	for i := range 60 {
		m, _ = m.Update(outputMsg(fmt.Sprintf("line %d\n", i)))
	}
	m, _ = m.Update(doneMsg{outcome: Ran})
	offset := func() int { mm := m.(model); return mm.out.YOffset() }
	before := offset()
	m, _ = m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelUp, X: 1, Y: 2})
	return before - offset()
}

func TestWheelScrollsThreeRowsByDefault(t *testing.T) {
	if got := scrolled(t, Host{}); got != 3 {
		t.Fatalf("want 3 rows a wheel event, got %d", got)
	}
}

func TestWheelStepSetsTheRows(t *testing.T) {
	if got := scrolled(t, Host{WheelStep: 1}); got != 1 {
		t.Fatalf("want 1 row a wheel event, got %d", got)
	}
}
