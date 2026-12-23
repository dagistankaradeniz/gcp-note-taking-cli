package session

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// kept runs commands and returns the last transcript the host was given.
func keptAfter(t *testing.T, keep func(string) bool, run func(m tea.Model) tea.Model) ([]string, int) {
	t.Helper()
	var got []string
	calls := 0
	h := Host{OnTranscript: func(l []string) { got = l; calls++ }, Keep: keep}
	run(session(t, h, 20))
	return got, calls
}

func runCmd(m tea.Model, line, output string) tea.Model {
	m = start(m, line)
	m, _ = m.Update(outputMsg(output))
	m, _ = m.Update(doneMsg{outcome: Ran})
	return m
}

func plain(lines []string) string { return ansi.Strip(strings.Join(lines, "\n")) }

func TestTranscriptKeepsFinishedCommands(t *testing.T) {
	got, _ := keptAfter(t, nil, func(m tea.Model) tea.Model {
		m = runCmd(m, "note list", "first note\n")
		return runCmd(m, "tag list", "work\n")
	})
	p := plain(got)
	for _, want := range []string{"note list", "first note", "tag list", "work"} {
		if !strings.Contains(p, want) {
			t.Fatalf("transcript lacks %q: %q", want, p)
		}
	}
}

func TestTranscriptLeavesOutWhatMayNotBeKept(t *testing.T) {
	keep := func(line string) bool { return !strings.Contains(line, "secret") }
	got, _ := keptAfter(t, keep, func(m tea.Model) tea.Model {
		m = runCmd(m, "note list", "visible\n")
		return runCmd(m, "note get secret", "decrypted body\n")
	})
	p := plain(got)
	if strings.Contains(p, "decrypted body") {
		t.Fatalf("kept output it may not: %q", p)
	}
	if !strings.Contains(p, "note get secret") || !strings.Contains(p, "not kept after a reload") || !strings.Contains(p, "visible") {
		t.Fatalf("want the command line and a note in place of its output: %q", p)
	}
}

func TestTranscriptForgetsOnClear(t *testing.T) {
	got, calls := keptAfter(t, nil, func(m tea.Model) tea.Model {
		m = runCmd(m, "note list", "x\n")
		m, _ = m.Update(tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl})
		return m
	})
	if len(got) != 0 || calls < 2 {
		t.Fatalf("want an empty transcript after Ctrl+L, got %q (%d calls)", got, calls)
	}
}

func TestTranscriptForgetsOnWipe(t *testing.T) {
	got, _ := keptAfter(t, nil, func(m tea.Model) tea.Model {
		m = runCmd(m, "note list", "x\n")
		m, _ = m.Update(wipedMsg("Locked"))
		return m
	})
	if len(got) != 0 {
		t.Fatalf("want an empty transcript after a wipe, got %q", got)
	}
}

func TestRestoreShowsKeptOutputAndCarriesOn(t *testing.T) {
	var first []string
	m := session(t, Host{OnTranscript: func(l []string) { first = l }}, 20)
	m = runCmd(m, "note list", "old output\n")

	var got []string
	m2 := session(t, Host{Restore: first, OnTranscript: func(l []string) { got = l }}, 20)
	if p := pane(m2); !strings.Contains(p, "old output") || !strings.Contains(p, "Restored after the page reloaded") {
		t.Fatalf("restored pane: %q", p)
	}
	runCmd(m2, "tag list", "new output\n")
	if p := plain(got); !strings.Contains(p, "old output") || !strings.Contains(p, "new output") || strings.Contains(p, "Restored after") {
		t.Fatalf("transcript after restore: %q", p)
	}
}
