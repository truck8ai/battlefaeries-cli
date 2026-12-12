package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/truck8ai/battlefaeries-cli/internal/client"
)

func init() {
	rootCmd.AddCommand(briefingCmd)
}

type briefingResponse struct {
	Guide              json.RawMessage          `json:"guide"`
	ApiRef             json.RawMessage          `json:"apiRef"`
	LatestChanges      []changelogEntry         `json:"latestChanges"`
	Player             client.PlayerStatus      `json:"player"`
	DailyRewards       *client.DailyRewards     `json:"dailyRewards"`
	ChangelogUpdatedAt string                   `json:"changelogUpdatedAt,omitempty"`
	Team               []client.StateFaerie     `json:"team"`
	Unequipped         []client.UnequippedItem  `json:"unequipped"`
	UnassignedSkills   []client.UnassignedSkill `json:"unassigned_skills"`
}

func formatBriefing(resp *briefingResponse) string {
	var sb strings.Builder
	bold := color.New(color.Bold)

	state := &stateResponse{
		Player:             resp.Player,
		DailyRewards:       resp.DailyRewards,
		ChangelogUpdatedAt: resp.ChangelogUpdatedAt,
		Team:               resp.Team,
		Unequipped:         resp.Unequipped,
		UnassignedSkills:   resp.UnassignedSkills,
	}
	sb.WriteString(formatState(state))

	if len(resp.LatestChanges) > 0 {
		sb.WriteString("\n")
		bold.Fprintln(&sb, "  Latest Updates")
		sb.WriteString("\n")
		sb.WriteString(formatChangelog(resp.LatestChanges))
	}

	sb.WriteString("\n  Use: bf briefing --json  for full cold-start payload (guide + api-ref + state)\n")
	sb.WriteString("  Or run: bf guide  |  bf api-ref\n")
	return sb.String()
}

var briefingCmd = &cobra.Command{
	Use:   "briefing",
	Short: "Show cold-start briefing (guide, API reference, recent changes, and full state)",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		data, err := c.Get("/briefing")
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		var resp briefingResponse
		if err := json.Unmarshal(data, &resp); err != nil {
			return fmt.Errorf("unexpected response: %w", err)
		}

		fmt.Print(formatBriefing(&resp))
		return nil
	},
}
