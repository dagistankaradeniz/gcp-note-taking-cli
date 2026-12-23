package session

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func rowsN(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("row %d", i)
	}
	return out
}

func TestScrollerViewPadsToItsSize(t *testing.T) {
	s := newScroller()
	s.SetWidth(8)
	s.SetHeight(3)
	s.SetContentLines([]string{"a", "\x1b[32mbb\x1b[m"})
	want := "a       \n\x1b[32mbb\x1b[m      \n        "
	if got := s.View(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestScrollerKeepsItsOffsetInRange(t *testing.T) {
	s := newScroller()
	s.SetWidth(10)
	s.SetHeight(4)
	s.SetContentLines(rowsN(10))
	s.GotoBottom()
	if s.YOffset() != 6 || !s.AtBottom() {
		t.Fatalf("bottom: offset %d", s.YOffset())
	}
	s.SetContentLines(rowsN(5)) // cleared some output
	if s.YOffset() != 1 {
		t.Fatalf("offset past the end: %d", s.YOffset())
	}
	s.ScrollUp(99)
	if s.YOffset() != 0 {
		t.Fatalf("offset before the start: %d", s.YOffset())
	}
}

func TestScrollerScrollsWithKeysAndWheel(t *testing.T) {
	s := newScroller()
	s.SetWidth(10)
	s.SetHeight(4)
	s.SetContentLines(rowsN(20))
	s.GotoBottom() // 16
	s, _ = s.Update(tea.KeyPressMsg{Code: tea.KeyPgUp})
	if s.YOffset() != 12 {
		t.Fatalf("PgUp: %d", s.YOffset())
	}
	s, _ = s.Update(tea.MouseWheelMsg{Button: tea.MouseWheelUp})
	if s.YOffset() != 9 {
		t.Fatalf("wheel: %d", s.YOffset())
	}
	s, _ = s.Update(tea.MouseWheelMsg{Button: tea.MouseWheelUp, Mod: tea.ModShift})
	if s.YOffset() != 9 {
		t.Fatalf("shift-wheel scrolled: %d", s.YOffset())
	}
	s, _ = s.Update(tea.KeyPressMsg{Code: tea.KeyPgDown})
	if s.YOffset() != 13 {
		t.Fatalf("PgDn: %d", s.YOffset())
	}
	if v := s.View(); !strings.HasPrefix(v, "row 13") {
		t.Fatalf("view starts at %q", v[:10])
	}
}
