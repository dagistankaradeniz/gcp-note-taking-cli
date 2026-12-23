//go:build !js

package cmd

import (
	"os"
	"syscall"
)

// hangupSignals end the session (clearing unlocked keys) when the
// terminal closes or the process is killed.
var hangupSignals = []os.Signal{syscall.SIGTERM, syscall.SIGHUP}
