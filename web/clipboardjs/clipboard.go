// Package clipboard stands in for github.com/atotto/clipboard in the
// browser build only (see ../go.mod). A browser page has no system
// clipboard a program can read; the web terminal pastes through the
// terminal's own bracketed paste instead, so these always fail.
package clipboard

import "errors"

// Unsupported is true: there's no clipboard tool in a browser.
var Unsupported = true

var errUnsupported = errors.New("clipboard: not available in the browser")

// ReadAll always fails in the browser.
func ReadAll() (string, error) { return "", errUnsupported }

// WriteAll always fails in the browser.
func WriteAll(string) error { return errUnsupported }
