package cmd

import (
	"errors"
	"fmt"
	"net/http"
	"os"

	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/auth"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/client"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/ui"
	"github.com/spf13/cobra"
)

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Revoke the stored login and clear it from this device",
	RunE: func(cmd *cobra.Command, args []string) error {
		store := storeForCurrent()
		// Only the stored login: a QUILLINK_TOKEN isn't this command's to
		// revoke. Failing to reach the server mustn't stop the local logout.
		sess, _ := store.LoadSession()
		revoked := sess.AccessToken == "" || revokeSession(resolveAPIBase(), store, sess) == nil
		store.DeleteSecretKeys()
		if err := store.Delete(); err != nil {
			return fmt.Errorf("clear credential: %w", err)
		}
		success("Logged out.")
		if !revoked {
			ui.Notice(os.Stderr, "Couldn't reach Quillink to revoke the token. Revoke it in Settings > Developer.")
		}
		return nil
	},
}

// revokeSession kills a stored sign-in on apiBase's server. A login whose
// hour has run out is refreshed first, since its refresh token would
// still work otherwise; a 401 after that means it's already dead.
func revokeSession(apiBase string, store auth.SessionStore, sess auth.Session) error {
	c := client.New(apiBase, sess.AccessToken)
	if sess.RefreshToken != "" {
		if sess.ClientID == "" {
			sess.ClientID = resolveClientID()
		}
		c.Refresh = func() (string, error) {
			next, err := auth.Refresh(client.New(apiBase, ""), store, sess)
			return next.AccessToken, err
		}
	}
	err := c.Do("POST", "/v1/auth/revoke", nil, nil, nil)
	if errors.Is(err, auth.ErrSignInExpired) {
		return nil
	}
	var apiErr *client.APIError
	if errors.As(err, &apiErr) && apiErr.Status == http.StatusUnauthorized {
		return nil
	}
	return err
}

func init() {
	rootCmd.AddCommand(logoutCmd)
}
