package cmd

import (
	"errors"
	"fmt"
	"net/http"
	"os"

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
		token, _ := store.Load()
		revoked := token == "" || revokeToken(resolveAPIBase(), token) == nil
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

// revokeToken kills token on apiBase's server. A 401 means it's already dead.
func revokeToken(apiBase, token string) error {
	err := client.New(apiBase, token).Do("POST", "/v1/auth/revoke", nil, nil, nil)
	var apiErr *client.APIError
	if errors.As(err, &apiErr) && apiErr.Status == http.StatusUnauthorized {
		return nil
	}
	return err
}

func init() {
	rootCmd.AddCommand(logoutCmd)
}
