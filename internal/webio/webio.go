// Package webio connects the CLI to the web app's terminal, where the
// same CLI runs compiled to WebAssembly (gcp-note-taking-cli/web). A
// browser has no pipes, files or programs, so the few places that need
// one ask the page through a Host instead. On a real terminal no Host is
// set and nothing here does anything.
package webio

import (
	"errors"
	"path"
	"strings"
	"sync"
	"unicode"
)

// Host is the page around the web terminal.
type Host interface {
	// Drain returns what was written to stdout and stderr since the last
	// call (the page collects it, see web/worker.js).
	Drain() []byte
	// Redirect sends stdout to a buffer instead of the terminal, for
	// --out; TakeRedirected empties that buffer.
	Redirect(on bool)
	TakeRedirected() []byte
	// Download offers data to the user as a file.
	Download(name string, data []byte) error
}

var (
	mu   sync.RWMutex
	host Host
)

// Set installs the page; nil removes it.
func Set(h Host) {
	mu.Lock()
	host = h
	mu.Unlock()
}

func current() Host {
	mu.RLock()
	defer mu.RUnlock()
	return host
}

// Enabled reports whether the CLI is running in the web terminal.
func Enabled() bool { return current() != nil }

// Drain is Host.Drain, or nothing outside the web terminal.
func Drain() []byte {
	if h := current(); h != nil {
		return h.Drain()
	}
	return nil
}

// Redirect is Host.Redirect.
func Redirect(on bool) {
	if h := current(); h != nil {
		h.Redirect(on)
	}
}

// TakeRedirected is Host.TakeRedirected.
func TakeRedirected() []byte {
	if h := current(); h != nil {
		return h.TakeRedirected()
	}
	return nil
}

// ErrNoHost: not running in the web terminal.
var ErrNoHost = errors.New("not running in the web terminal")

// Download offers data as a file named after path's last element, made
// safe by SafeName. It returns the name used.
func Download(p string, data []byte) (string, error) {
	h := current()
	if h == nil {
		return "", ErrNoHost
	}
	name := SafeName(p)
	return name, h.Download(name, data)
}

const maxNameLen = 120

// SafeName is a download's file name: only the last element of p (no
// folders), without control or bidi characters or characters that
// aren't allowed in file names, and at most maxNameLen characters. Note
// titles end up in these names, so nothing in one may steer where the
// file goes or how its name reads.
func SafeName(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	base := path.Base(p)
	var b strings.Builder
	for _, r := range base {
		switch {
		case unicode.IsControl(r), unicode.Is(unicode.Bidi_Control, r),
			unicode.Is(unicode.Cf, r), strings.ContainsRune(`<>:"/\|?*`, r):
			continue
		}
		b.WriteRune(r)
	}
	name := strings.Trim(b.String(), " .")
	if r := []rune(name); len(r) > maxNameLen {
		name = string(r[len(r)-maxNameLen:])
	}
	if name == "" {
		return "quillink-download"
	}
	return name
}
