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
	noteSearchLimit            int
	noteSearchIncludeSensitive bool
	noteSearchTags             []string
	noteSearchMatch            string
)

// GET /v1/notes/search is a real server-side endpoint (v1_notes.py),
// added specifically for API/MCP consumers -- it also correctly excludes
// locked-note bodies from the substring match. Use it directly instead of
// paging through notes and filtering client-side.
var noteSearchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search notes by title/content (server-side, full account)",
	Example: `  quillink note search "weekly review"
  quillink note search budget --tags work
  quillink note search budget --output md --out results.md`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		var resp client.NoteListResponse
		q := url.Values{}
		q.Set("q", args[0])
		q.Set("limit", strconv.Itoa(noteSearchLimit))
		if err := addTagFilter(q, noteSearchTags, noteSearchMatch); err != nil {
			return err
		}
		if err := c.Do("GET", "/v1/notes/search", q, nil, &resp); err != nil {
			return err
		}
		applySensitiveMasking(resp.Notes, noteSearchIncludeSensitive)

		if jsonOutput {
			return output.JSON(resp)
		}
		printNoteTable(resp.Notes)
		if resp.HasMore {
			fmt.Fprintf(os.Stderr, "\nMore matches available. Narrow your query or raise --limit (currently %d).\n", noteSearchLimit)
		}
		return nil
	},
}

func init() {
	noteSearchCmd.Flags().IntVar(&noteSearchLimit, "limit", 50, "max matches to return")
	noteSearchCmd.Flags().StringSliceVar(&noteSearchTags, "tags", nil, "only search notes with these tags (comma-separated; see --match)")
	noteSearchCmd.Flags().StringVar(&noteSearchMatch, "match", "all", "how --tags match (all: every tag; any: at least one)")
	noteSearchCmd.Flags().BoolVar(&noteSearchIncludeSensitive, "include-sensitive", false, "include masked/sensitive fields unmasked")
	noteCmd.AddCommand(noteSearchCmd)
}
