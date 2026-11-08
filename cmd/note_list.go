package cmd

import (
	"fmt"
	"net/url"
	"os"
	"strconv"

	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/client"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	noteListFolderID         string
	noteListLimit            int
	noteListStartAfter       string
	noteListIncludeSensitive bool
	noteListTags             []string
	noteListMatch            string
)

var noteListCmd = &cobra.Command{
	Use:   "list",
	Short: "List notes",
	Example: `  quillink note list
  quillink note list --tags work,urgent --match any
  quillink note list --folder <folder-id> --limit 20
  quillink note list --output csv --out notes.csv`,
	RunE: func(cmd *cobra.Command, args []string) error {
		q := url.Values{}
		if noteListFolderID != "" {
			q.Set("folder_id", noteListFolderID)
		}
		q.Set("limit", strconv.Itoa(noteListLimit))
		if noteListStartAfter != "" {
			q.Set("start_after", noteListStartAfter)
		}
		if err := addTagFilter(q, noteListTags, noteListMatch); err != nil {
			return err
		}

		c := newClient()
		dek, err := resolveZkDek(c)
		if err != nil {
			return err
		}
		if dek != nil && len(noteListTags) > 0 {
			// The server can't filter by encrypted tags.
			return printZkTagged(c, dek, noteListTags, noteListMatch == "all", noteListLimit, noteListFolderID)
		}
		var resp client.NoteListResponse
		if err := c.Do("GET", "/v1/notes", q, nil, &resp); err != nil {
			return err
		}
		for i := range resp.Notes {
			decryptNoteZK(dek, &resp.Notes[i])
		}
		applySensitiveMasking(resp.Notes, noteListIncludeSensitive)

		if jsonOutput {
			return output.JSON(resp)
		}
		printNoteTable(resp.Notes)
		if resp.HasMore && len(resp.Notes) > 0 {
			last := resp.Notes[len(resp.Notes)-1]
			hint := "quillink note list"
			if len(noteListTags) > 0 {
				hint += fmt.Sprintf(" --tags %s --match %s", joinTags(noteListTags), noteListMatch)
			}
			fmt.Fprintf(os.Stderr, "\nMore notes available. Continue with:\n  %s --start-after %s\n", hint, last.ID)
		}
		return nil
	},
}

func init() {
	noteListCmd.Flags().StringVar(&noteListFolderID, "folder", "", "filter by folder ID")
	noteListCmd.Flags().IntVar(&noteListLimit, "limit", 50, "max notes to return")
	noteListCmd.Flags().StringVar(&noteListStartAfter, "start-after", "", "resume listing after this note ID (see has_more/next page hint)")
	noteListCmd.Flags().StringSliceVar(&noteListTags, "tags", nil, "only notes with these tags (comma-separated; see --match)")
	noteListCmd.Flags().StringVar(&noteListMatch, "match", "all", "how --tags match (all: every tag; any: at least one)")
	noteListCmd.Flags().BoolVar(&noteListIncludeSensitive, "include-sensitive", false, "include masked/sensitive fields unmasked")
	noteCmd.AddCommand(noteListCmd)
}

func printNoteTable(notes []client.Note) {
	rows := make([][]string, 0, len(notes))
	for _, n := range notes {
		folder := "-"
		if n.FolderID != nil {
			folder = *n.FolderID
		}
		rows = append(rows, []string{n.ID, noteTitleCell(n), folder, n.UpdatedAt})
	}
	output.Table([]string{"ID", "TITLE", "FOLDER", "UPDATED"}, rows)
}

// noteTitleCell marks pinned, locked and Vault notes on a terminal; piped
// output keeps the bare title.
func noteTitleCell(n client.Note) string {
	if !richTable() {
		return n.Title
	}
	var marks string
	if n.Pinned {
		marks += "📌 "
	}
	if n.Locked || n.NoteEncrypted {
		marks += "🔒 "
	}
	if n.VaultEncrypted {
		marks += "🛡 "
	}
	return marks + n.Title
}

// applySensitiveMasking is a placeholder for the CLI-side counterpart of
// the web app's sensitive-text masking (see CLI Access Confluence page,
// "Sensitive/hidden fields"). Note content masking happens server-side
// today (the API itself doesn't return sensitive spans unless
// include_sensitive is set) -- this hook exists so a future client-side
// masking pass has one place to live rather than being scattered across
// list/get/search.
func applySensitiveMasking(_ []client.Note, _ bool) {}
