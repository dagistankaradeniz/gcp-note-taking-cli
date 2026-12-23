package cmd

import "testing"

func TestKeepableLine(t *testing.T) {
	for line, want := range map[string]bool{
		"note list":                 true,
		"quillink task list --open": true,
		"note get abc":              true,
		"note unlock abc":           false,
		"vault list":                false,
		"zk status":                 false,
		"login":                     false,
		"note list --token qlk_x":   false,
		"note list --token=qlk_x":   false,
		"note get 'unclosed":        false,
	} {
		if got := keepableLine(line); got != want {
			t.Errorf("keepableLine(%q) = %v, want %v", line, got, want)
		}
	}
}
