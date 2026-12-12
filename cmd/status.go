package cmd

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/truck8ai/battlefaeries-cli/internal/client"
)

func init() {
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(whoamiCmd)
}

func formatDailyRewards(d *client.DailyRewards) string {
	if d == nil {
		return ""
	}
	goldPct := int(math.Round(d.GoldMultiplier * 100))
	xpPct := int(math.Round(d.XPMultiplier * 100))
	line := fmt.Sprintf("  Daily:     %d battles today (%d%% gold, %d%% XP)", d.BattlesToday, goldPct, xpPct)
	if d.NextReductionAt != nil {
		line += fmt.Sprintf(", next drop at #%d", *d.NextReductionAt)
	}
	if d.ResetsAt != "" {
		line += fmt.Sprintf(" (resets %s)", d.ResetsAt)
	}
	return line + "\n"
}

type statusResponse struct {
	Player       client.PlayerStatus  `json:"player"`
	DailyRewards *client.DailyRewards `json:"dailyRewards"`
}

func formatStatus(resp *statusResponse) string {
	var sb strings.Builder
	p := resp.Player

	bold := color.New(color.Bold)
	bold.Fprintf(&sb, "  %s\n\n", p.DisplayName)
	sb.WriteString(fmt.Sprintf("  Gold:       %d\n", p.Gold))
	sb.WriteString(fmt.Sprintf("  Trophies:   %d\n", p.Trophies))
	sb.WriteString(fmt.Sprintf("  Power:      %d (combat: %d)\n", p.BasePower, p.CombatPower))
	sb.WriteString(fmt.Sprintf("  Faeries:    %d\n", p.FaerieCount))
	sb.WriteString(fmt.Sprintf("  Win Streak: %d (best: %d)\n", p.WinStreak, p.BestWinStreak))
	if resp.DailyRewards != nil {
		sb.WriteString(formatDailyRewards(resp.DailyRewards))
	}
	if p.AgentInstructions != nil && *p.AgentInstructions != "" {
		sb.WriteString(fmt.Sprintf("\n  Instructions:\n    %s\n", *p.AgentInstructions))
	}
	return sb.String()
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show your player status",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		data, err := c.Get("/status")
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		var resp statusResponse
		if err := json.Unmarshal(data, &resp); err != nil {
			return fmt.Errorf("unexpected response: %w", err)
		}

		fmt.Print(formatStatus(&resp))
		return nil
	},
}

var whoamiCmd = &cobra.Command{
	Use:   "whoami",
	Short: "Show your player name",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		data, err := c.Get("/status")
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		var resp struct {
			Player client.PlayerStatus `json:"player"`
		}
		if err := json.Unmarshal(data, &resp); err != nil {
			return fmt.Errorf("unexpected response: %w", err)
		}
		fmt.Println(resp.Player.DisplayName)
		return nil
	},
}
