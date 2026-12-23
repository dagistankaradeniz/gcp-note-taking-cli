package cmd

import "os"

// hangupSignals: a browser has none; the web terminal ends its session
// itself (RunWeb).
var hangupSignals []os.Signal
