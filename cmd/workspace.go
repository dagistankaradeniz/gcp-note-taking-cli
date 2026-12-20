package cmd

import (
	"fmt"
	"os"

	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/auth"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/client"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/output"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/ui"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/workspace"
	"github.com/spf13/cobra"
)

var workspaceCmd = &cobra.Command{
	Use:   "workspace",
	Short: "Manage named environment/account profiles",
	Long: `A workspace is a named api-base + optional OAuth client_id + its own
stored credential. Define one per environment (prod/staging/local) or
per account (multiple logins against the same environment) and switch
between them with --workspace, $QUILLINK_WORKSPACE, or "workspace use".

Everyone who never runs this command sees no change: plain "quillink
login"/"note list"/etc. keep using the original single stored credential
until you opt in by adding a workspace.`,
}

var (
	wsAddAPIBase  string
	wsAddClientID string
)

var workspaceAddCmd = &cobra.Command{
	Use:   "add <name>",
	Short: "Define a new workspace",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		if wsAddAPIBase == "" {
			return fmt.Errorf("--api-base is required")
		}
		reg, err := workspace.Load()
		if err != nil {
			return err
		}
		reg.Workspaces[name] = workspace.Workspace{Name: name, APIBase: wsAddAPIBase, ClientID: wsAddClientID}
		if err := reg.Save(); err != nil {
			return err
		}
		success("Workspace %q added (%s). Run `quillink workspace login %s` to sign in.", name, wsAddAPIBase, name)
		return nil
	},
}

var workspaceLoginCmd = &cobra.Command{
	Use:   "login <name>",
	Short: "Attach a credential to a workspace (PAT via --token/$QUILLINK_TOKEN, or OAuth device grant otherwise)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		reg, err := workspace.Load()
		if err != nil {
			return err
		}
		w, ok := reg.Get(name)
		if !ok {
			return fmt.Errorf("unknown workspace %q; run `quillink workspace add %s --api-base <url>` first", name, name)
		}

		// A PAT (--token or $QUILLINK_TOKEN) skips OAuth entirely --
		// useful for environments like local dev that don't have an
		// OAuth client_id registered yet (OAuth login would otherwise
		// fail with "Unknown client_id").
		token := tokenFlag
		if token == "" {
			token = os.Getenv("QUILLINK_TOKEN")
		}
		if token == "" {
			cid := w.ClientID
			if cid == "" {
				cid = resolveClientID()
			}
			c := client.New(w.APIBase, "")
			sess, err := auth.Login(c, cid, shouldOpenBrowser(), loginView())
			if err != nil {
				return err
			}
			auth.NewStoreFor(name).DeleteSecretKeys()
			if err := auth.NewStoreFor(name).SaveSession(sess); err != nil {
				return fmt.Errorf("save credential: %w", err)
			}
			success("Logged in to workspace %q.", name)
			return nil
		}
		auth.NewStoreFor(name).DeleteSecretKeys()
		if err := auth.NewStoreFor(name).Save(token); err != nil {
			return fmt.Errorf("save credential: %w", err)
		}
		success("Logged in to workspace %q.", name)
		return nil
	},
}

var workspaceUseCmd = &cobra.Command{
	Use:   "use <name>",
	Short: "Set the current workspace for future commands",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		reg, err := workspace.Load()
		if err != nil {
			return err
		}
		if _, ok := reg.Get(name); !ok {
			return fmt.Errorf("unknown workspace %q; run `quillink workspace add %s --api-base <url>` first", name, name)
		}
		reg.Current = name
		if err := reg.Save(); err != nil {
			return err
		}
		success("Current workspace set to %q.", name)
		return nil
	},
}

var workspaceListCmd = &cobra.Command{
	Use:   "list",
	Short: "List configured workspaces",
	RunE: func(cmd *cobra.Command, args []string) error {
		reg, err := workspace.Load()
		if err != nil {
			return err
		}
		if jsonOutput {
			return output.JSON(reg)
		}
		rows := make([][]string, 0, len(reg.Workspaces))
		for name, w := range reg.Workspaces {
			current := ""
			if name == reg.Current {
				current = "*"
			}
			loggedIn := "no"
			if _, err := auth.NewStoreFor(name).Load(); err == nil {
				loggedIn = "yes"
			}
			rows = append(rows, []string{current, name, w.APIBase, loggedIn})
		}
		output.Table([]string{"", "NAME", "API BASE", "LOGGED IN"}, rows)
		return nil
	},
}

var workspaceRemoveCmd = &cobra.Command{
	Use:   "remove <name>",
	Short: "Remove a workspace, revoking its login and forgetting it here",
	Long: `Removes a workspace, after showing it and asking you to confirm. --force
skips the question, and scripts and CI must pass it.`,
	Annotations: confirmsDelete,
	Args:        cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := canConfirm(); err != nil {
			return err
		}
		name := args[0]
		reg, err := workspace.Load()
		if err != nil {
			return err
		}
		w, known := reg.Get(name)
		if !known {
			return fmt.Errorf("no workspace named %q; `quillink workspace list` shows yours", name)
		}
		ok, err := confirmDelete("workspace", []ui.Field{
			{Label: "Name", Value: name},
			{Label: "API base", Value: w.APIBase},
			{Label: "Effect", Value: "signs it out: revokes its login on the server and forgets it on this device"},
		})
		if err != nil || !ok {
			return err
		}
		delete(reg.Workspaces, name)
		if reg.Current == name {
			reg.Current = ""
		}
		if err := reg.Save(); err != nil {
			return err
		}
		// Like logout: revoke first, so no live token outlives the
		// workspace. An unreachable server mustn't stop the removal.
		store := auth.NewStoreFor(name)
		sess, _ := store.LoadSession()
		revoked := sess.AccessToken == "" || revokeSession(w.APIBase, store, sess) == nil
		store.DeleteSecretKeys()
		_ = store.Delete()
		success("Workspace %q removed.", name)
		if !revoked {
			ui.Notice(os.Stderr, "Couldn't reach Quillink to revoke the workspace's token. Revoke it in Settings > Developer.")
		}
		return nil
	},
}

func init() {
	workspaceAddCmd.Flags().StringVar(&wsAddAPIBase, "api-base", "", "API base URL for this workspace (required)")
	workspaceAddCmd.Flags().StringVar(&wsAddClientID, "client-id", "", "OAuth client_id for this workspace's login (default: global --client-id/$QUILLINK_CLIENT_ID/build-time default)")

	workspaceLoginCmd.Flags().BoolVar(&noBrowser, "no-browser", false, "print the sign-in link instead of opening the browser")
	workspaceCmd.AddCommand(workspaceAddCmd, workspaceLoginCmd, workspaceUseCmd, workspaceListCmd, workspaceRemoveCmd)
	rootCmd.AddCommand(workspaceCmd)
}
