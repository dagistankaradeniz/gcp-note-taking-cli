//go:build js && wasm

// Command web is the Quillink CLI for the web app's terminal: the same
// command tree and session as the `quillink` binary (../cmd), compiled to
// WebAssembly and run in a Web Worker per terminal tab (worker.js). Only
// the terminal around it differs; see cmd/web.go.
package main

import (
	"io"
	"sync"
	"syscall/js"

	"github.com/dagistankaradeniz/gcp-note-taking-cli/cmd"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/session"
)

// host is worker.js's quillinkHost object.
var host = js.Global().Get("quillinkHost")

func bytesToJS(b []byte) js.Value {
	u := js.Global().Get("Uint8Array").New(len(b))
	js.CopyBytesToJS(u, b)
	return u
}

func bytesFromJS(v js.Value) []byte {
	if v.IsNull() || v.IsUndefined() {
		return nil
	}
	b := make([]byte, v.Get("length").Int())
	js.CopyBytesToGo(b, v)
	return b
}

// terminal is what the session draws: straight to the tab's xterm.js.
type terminal struct{}

func (terminal) Write(p []byte) (int, error) {
	host.Call("write", bytesToJS(p))
	return len(p), nil
}

// page is webio.Host: stdout/stderr are collected by worker.js's fs
// shim, files become downloads.
type page struct{}

func (page) Drain() []byte          { return bytesFromJS(host.Call("drain")) }
func (page) Redirect(on bool)       { host.Call("redirect", on) }
func (page) TakeRedirected() []byte { return bytesFromJS(host.Call("takeRedirected")) }
func (page) Download(name string, data []byte) error {
	host.Call("download", name, bytesToJS(data))
	return nil
}

func main() {
	cfg := js.Global().Get("quillinkConfig")
	var history []string
	if h := cfg.Get("history"); h.Truthy() {
		for i := 0; i < h.Length(); i++ {
			history = append(history, h.Index(i).String())
		}
	}

	// Keys typed in the tab, in order; written off the JS callback so a
	// busy session never blocks the page.
	in, inW := io.Pipe()
	keys := make(chan string, 256)
	go func() {
		for k := range keys {
			_, _ = io.WriteString(inW, k)
		}
	}()
	var once sync.Once
	js.Global().Set("quillinkInput", js.FuncOf(func(_ js.Value, args []js.Value) any {
		keys <- args[0].String()
		return nil
	}))
	js.Global().Set("quillinkResize", js.FuncOf(func(_ js.Value, args []js.Value) any {
		go session.Resize(args[0].Int(), args[1].Int())
		return nil
	}))

	end := func(reason string) { once.Do(func() { host.Call("end", reason) }) }
	err := cmd.RunWeb(cmd.WebOptions{
		Token:      func() string { return host.Call("token").String() },
		APIBase:    cfg.Get("apiBase").String(),
		Production: cfg.Get("production").Bool(),
		Input:      in,
		Output:     terminal{},
		Width:      cfg.Get("cols").Int(),
		Height:     cfg.Get("rows").Int(),
		Dark:       cfg.Get("dark").Bool(),
		History:    history,
		OnHistory:  func(line string) { host.Call("history", line) },
		Host:       page{},
		Open:       func(url string) error { host.Call("open", url); return nil },
		End:        end,
	})
	if err != nil {
		host.Call("error", err.Error())
	}
	end("exit")
}
