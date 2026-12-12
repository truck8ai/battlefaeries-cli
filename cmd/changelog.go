package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var changelogLimit int

func init() {
	rootCmd.AddCommand(changelogCmd)
	changelogCmd.Flags().IntVar(&changelogLimit, "limit", 3, "Number of updates to show (0 for all)")
}

type changelogEntry struct {
	Date           string   `json:"date"`
	Title          string   `json:"title"`
	Items          []string `json:"items"`
	ForBotBuilders []string `json:"forBotBuilders"`
}

var changelogCmd = &cobra.Command{
	Use:   "changelog",
	Short: "Show recent game updates",
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newPublicClient()

		data, err := c.Get("/changelog")
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		var resp struct {
			Changelog []changelogEntry `json:"changelog"`
		}
		if err := json.Unmarshal(data, &resp); err != nil {
			return fmt.Errorf("unexpected response: %w", err)
		}

		entries := resp.Changelog
		if changelogLimit > 0 && len(entries) > changelogLimit {
			entries = entries[:changelogLimit]
		}

		fmt.Print(formatChangelog(entries))
		return nil
	},
}

func formatChangelog(entries []changelogEntry) string {
	var sb strings.Builder
	bold := color.New(color.Bold)
	dim := color.New(color.Faint)
	for i, e := range entries {
		if i > 0 {
			sb.WriteString("\n")
		}
		bold.Fprintf(&sb, "  %s", e.Title)
		dim.Fprintf(&sb, "  %s\n", e.Date)
		for _, item := range e.Items {
			sb.WriteString(fmt.Sprintf("    - %s\n", plainText(item)))
		}
		if len(e.ForBotBuilders) > 0 {
			sb.WriteString("\n    For bot builders:\n")
			for _, item := range e.ForBotBuilders {
				sb.WriteString(fmt.Sprintf("    - %s\n", plainText(item)))
			}
		}
	}
	return sb.String()
}

// plainText drops the backticks used for inline code.
func plainText(s string) string {
	return strings.ReplaceAll(s, "`", "")
}
