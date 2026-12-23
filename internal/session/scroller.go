package session

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// scroller is the output pane: rows already wrapped to its width (wrapRows),
// scrolled up and down. It does what the session used bubbles' viewport
// for, minus what it never used (horizontal scrolling, soft wrap, styles,
// key bindings beyond PgUp/PgDn). Setting its content costs nothing: the
// viewport measured every row's width each time, and output streams in as
// many small chunks, each one re-setting the whole history.
type scroller struct {
	rows          []string
	width, height int
	y             int
	// wheel is how many rows a wheel event scrolls.
	wheel int
}

func newScroller() scroller { return scroller{wheel: 3} }

func (p *scroller) SetWidth(w int)  { p.width = max(w, 0) }
func (p *scroller) SetHeight(h int) { p.height = max(h, 0); p.SetYOffset(p.y) }
func (p scroller) Height() int      { return p.height }

// SetContentLines replaces the rows, keeping the scroll position where it
// still can be.
func (p *scroller) SetContentLines(rows []string) {
	p.rows = rows
	p.SetYOffset(p.y)
}

func (p scroller) maxY() int      { return max(len(p.rows)-p.height, 0) }
func (p scroller) YOffset() int   { return p.y }
func (p scroller) AtBottom() bool { return p.y >= p.maxY() }

func (p *scroller) SetYOffset(y int) { p.y = min(max(y, 0), p.maxY()) }
func (p *scroller) GotoBottom()      { p.y = p.maxY() }
func (p *scroller) ScrollUp(n int)   { p.SetYOffset(p.y - n) }
func (p *scroller) ScrollDown(n int) { p.SetYOffset(p.y + n) }

// Update scrolls for PgUp/PgDn and the wheel (not shift-wheel: that's a
// sideways scroll in terminals, and the rows always fit).
func (p scroller) Update(msg tea.Msg) (scroller, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "pgup":
			p.ScrollUp(p.height)
		case "pgdown":
			p.ScrollDown(p.height)
		}
	case tea.MouseWheelMsg:
		if msg.Mod.Contains(tea.ModShift) {
			break
		}
		switch msg.Button {
		case tea.MouseWheelUp:
			p.ScrollUp(p.wheel)
		case tea.MouseWheelDown:
			p.ScrollDown(p.wheel)
		}
	}
	return p, nil
}

// View is the rows in sight, each padded to the width, and blank rows
// under them to fill the height.
func (p scroller) View() string {
	if p.width == 0 || p.height == 0 {
		return ""
	}
	out := make([]string, p.height)
	for i := range out {
		row := ""
		if r := p.y + i; r < len(p.rows) {
			row = p.rows[r]
		}
		w := ansi.StringWidth(row)
		if w > p.width {
			row, w = ansi.Truncate(row, p.width, ""), p.width
		}
		out[i] = row + strings.Repeat(" ", p.width-w)
	}
	return strings.Join(out, "\n")
}
