package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/charmbracelet/colorprofile"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/browser"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/client"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/session"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/style"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/ui"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/webio"
	"github.com/spf13/cobra"
)

// The web terminal: this same CLI, compiled to WebAssembly (../web), in a
// terminal panel of the web and desktop apps. It is the session the CLI
// opens on a real terminal, banner and all; only these differ:
//
//   - It signs in with the account signed in to the page: a short-lived
//     token per tab, renewed by the page (Token). Nothing is stored, and
//     login, logout and workspace say how it works there instead.
//   - --token, --api-base, --workspace and --client-id are refused, so
//     nothing typed or pasted can send the token anywhere else.
//   - Files (--out, note export, canvas export, attachment download) are
//     downloads (webio).

// WebOptions is what the page gives the web terminal.
type WebOptions struct {
	// Token is the tab's current credential; the page renews it.
	Token func() string
	// APIBase is the page's own origin.
	APIBase    string
	Production bool
	Input      io.Reader
	Output     io.Writer
	Width      int
	Height     int
	Dark       bool
	// History is the tab's earlier commands, oldest first; OnHistory
	// hears new ones.
	History   []string
	OnHistory func(line string)
	// Transcript is the tab's output kept from before a page reload;
	// OnTranscript hears what may be kept now (see keepableLine).
	Transcript   []string
	OnTranscript func(lines []string)
	Host         webio.Host
	// Open opens a web link in a new browser tab.
	Open func(url string) error
	// End tells the page the session ended from inside (logout).
	End func(reason string)
}

var webMode *WebOptions

// RunWeb runs the session in the web terminal until it ends.
func RunWeb(o WebOptions) error {
	if o.Token == nil || o.Input == nil || o.Output == nil || o.Host == nil {
		return errors.New("web terminal: missing options")
	}
	webMode = &o
	webio.Set(o.Host)
	browser.SetOpener(o.Open)
	// The page's terminal is a terminal (xterm.js, 24-bit colour), though
	// stdout can't show it: command output and the session keep their colour.
	style.TreatAsTerminal(os.Stdout, os.Stderr)
	ui.SetProfile(colorprofile.TrueColor)
	loginCmd.RunE = webLogin
	logoutCmd.RunE = webLogout
	for _, c := range append([]*cobra.Command{workspaceCmd}, workspaceCmd.Commands()...) {
		c.RunE = webWorkspace
	}
	err := runSession(sessionOptions{
		input: o.Input, output: o.Output, width: o.Width, height: o.Height,
		dark: o.Dark, history: o.History, onHistory: o.OnHistory,
		// The page sends a wheel event per row scrolled (see the web
		// terminal's wheel handler): one row each.
		wheelStep: 1,
		restore:   o.Transcript, onTranscript: o.OnTranscript,
	})
	if errors.Is(err, session.ErrInterrupted) {
		return nil
	}
	return err
}

// webOnlyAccount refuses the flags that pick another server or
// credential: in the web terminal the token is the page's sign-in, and
// must never be sent anywhere else.
func webOnlyAccount(c *cobra.Command) error {
	if webMode == nil {
		return nil
	}
	for _, name := range []string{"token", "api-base", "workspace", "client-id"} {
		if f := c.Flags().Lookup(name); f != nil && f.Changed {
			return fmt.Errorf("--%s isn't available in the web terminal: it always uses the Quillink account you're signed in to here", name)
		}
	}
	return nil
}

func webLogin(*cobra.Command, []string) error {
	who := "your Quillink account"
	if st, err := accountStatus(); err == nil && st.Email != "" {
		who = st.Email
	}
	ui.Notice(os.Stdout, "You're signed in as "+who+". The web terminal always uses the account signed in to Quillink here; to use another one, sign in to Quillink with it.")
	return nil
}

func webLogout(*cobra.Command, []string) error {
	// Ends this tab's session on the server; the page then shows why.
	err := newClient().Do("POST", "/v1/auth/revoke", nil, nil, nil)
	if apiErr, ok := err.(*client.APIError); ok && apiErr.Status == 401 {
		err = nil
	}
	if err != nil {
		return err
	}
	success("Logged out of this terminal.")
	if webMode.End != nil {
		webMode.End("logout")
	}
	return nil
}

func webWorkspace(*cobra.Command, []string) error {
	ui.Notice(os.Stdout, "Workspaces aren't used in the web terminal: it always works on the Quillink account you're signed in to here.")
	return nil
}
