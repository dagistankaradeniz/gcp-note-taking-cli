package cmd

import (
	"fmt"
	"net/url"
	"os"

	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/client"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/ui"
	"github.com/spf13/cobra"
)

var findCmd = &cobra.Command{
	Use:   "find <id>",
	Short: "Show a note, canvas, task or folder from its id",
	Long: `Works out what an id belongs to and shows it, the same as that kind's
get command. Only active items are found: nothing in the trash or the Vault.`,
	Example: `  quillink find <id>
  quillink find <id> --output yaml`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var item client.LookupResponse
		if err := newClient().Do("GET", "/v1/lookup/"+url.PathEscape(args[0]), nil, nil, &item); err != nil {
			return err
		}
		get, ok := map[string]*cobra.Command{
			"note": noteGetCmd, "canvas": canvasGetCmd, "task": taskGetCmd, "folder": folderGetCmd,
		}[item.Kind]
		if !ok {
			return fmt.Errorf("%s is a %s, which this version can't show -- update the CLI", item.ID, item.Kind)
		}
		ui.Notice(os.Stderr, "Found a "+item.Kind)
		return get.RunE(get, []string{item.ID})
	},
}

func init() {
	rootCmd.AddCommand(findCmd)
}
