package webio

import "testing"

func TestSafeName(t *testing.T) {
	for in, want := range map[string]string{
		"notes.md":                 "notes.md",
		"../../etc/passwd":         "passwd",
		`..\..\Windows\win.ini`:    "win.ini",
		"/":                        "quillink-download",
		"":                         "quillink-download",
		"..":                       "quillink-download",
		"a\x1b]8;;evil\x07b.md":    "a]8;;evilb.md",
		"invoice\u202Efdp.exe":     "invoicefdp.exe",
		"what?:*<>|\".txt":         "what.txt",
		"  spaced name.png  ":      "spaced name.png",
		"zero\u200bwidth\ufeff.md": "zerowidth.md",
	} {
		if got := SafeName(in); got != want {
			t.Errorf("SafeName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNoHost(t *testing.T) {
	if Enabled() || Drain() != nil || TakeRedirected() != nil {
		t.Fatal("no host should do nothing")
	}
	if _, err := Download("x", nil); err != ErrNoHost {
		t.Fatalf("Download without a host: %v", err)
	}
}
