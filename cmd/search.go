package cmd

import (
	"fmt"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/client"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/output"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/ui"
	"github.com/spf13/cobra"
)

// searchMaxLimit is the most GET /v1/search returns per kind.
const searchMaxLimit = 25

var searchKinds = []string{"note", "task", "canvas"}

var (
	searchKindFilter []string
	searchLimit      int
)

var searchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search notes, tasks and canvases at once",
	Long: `Notes match on title and body, tasks on title and description (including
tasks shared with you), canvases on title and tags. Results are newest first.
Follow up with ` + "`quillink find <id>`" + ` to open one. Zero-Knowledge accounts can't
search this way: the server can't read their content.`,
	Example: `  quillink search budget
  quillink search budget --kind task,canvas
  quillink search budget --limit 25 --output json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		q, err := searchQuery(args[0], searchKindFilter, searchLimit)
		if err != nil {
			return err
		}
		var resp client.SearchResponse
		if err := newClient().Do("GET", "/v1/search", q, nil, &resp); err != nil {
			return err
		}
		if jsonOutput {
			return output.JSON(resp)
		}
		if len(resp.Results) == 0 {
			ui.Notice(os.Stderr, "No matches.")
		} else {
			printSearchTable(resp.Results)
		}
		if resp.HasMore {
			fmt.Fprintf(os.Stderr, "\nMore matches available. Narrow your query or raise --limit (currently %d, at most %d per kind).\n", searchLimit, searchMaxLimit)
		}
		if skipped := skippedKinds(q["kinds"], resp.Searched); len(skipped) > 0 {
			fmt.Fprintf(os.Stderr, "\nNot searched, this sign-in can't read them: %s\n", strings.Join(skipped, ", "))
		}
		return nil
	},
}

// searchQuery builds the request, refusing what the server would only
// reject less clearly.
func searchQuery(text string, kinds []string, limit int) (url.Values, error) {
	if limit < 1 || limit > searchMaxLimit {
		return nil, fmt.Errorf("--limit must be between 1 and %d", searchMaxLimit)
	}
	if len(kinds) == 0 {
		kinds = searchKinds
	}
	q := url.Values{}
	q.Set("q", text)
	q.Set("limit", strconv.Itoa(limit))
	for _, kind := range kinds {
		if !slices.Contains(searchKinds, kind) {
			return nil, fmt.Errorf("unknown --kind %q: use %s", kind, strings.Join(searchKinds, ", "))
		}
		q.Add("kinds", kind)
	}
	return q, nil
}

func skippedKinds(asked, searched []string) []string {
	var skipped []string
	for _, kind := range asked {
		if !slices.Contains(searched, kind) {
			skipped = append(skipped, kind)
		}
	}
	return skipped
}

func printSearchTable(results []client.SearchResult) {
	rows := make([][]string, 0, len(results))
	for _, r := range results {
		rows = append(rows, []string{r.ID, r.Kind, r.Title, r.UpdatedAt})
	}
	output.Table([]string{"ID", "KIND", "TITLE", "UPDATED"}, rows)
}

func init() {
	searchCmd.Flags().StringSliceVar(&searchKindFilter, "kind", nil, "only these kinds (comma-separated): note, task, canvas")
	searchCmd.Flags().IntVar(&searchLimit, "limit", 10, "max matches per kind (at most 25)")
	rootCmd.AddCommand(searchCmd)
}
