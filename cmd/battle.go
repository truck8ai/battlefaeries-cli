package cmd

import (
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/truck8ai/battlefaeries-cli/internal/client"
	"github.com/truck8ai/battlefaeries-cli/internal/format"
)

var (
	battleListPage        int
	battleListLimit       int
	battleListSort        string
	battleListBots        string
	battleListMinTrophies int
	battleListMaxTrophies int
)

func init() {
	battleListCmd.Flags().IntVar(&battleListPage, "page", 1, "Page number")
	battleListCmd.Flags().IntVar(&battleListLimit, "limit", 20, "Opponents per page (1-50)")
	battleListCmd.Flags().StringVar(&battleListSort, "sort", "closest", "Sort order: closest, trophies_desc, trophies_asc, power_desc, power_asc")
	battleListCmd.Flags().StringVar(&battleListBots, "bots", "all", "House bots filter: all, only, exclude")
	battleListCmd.Flags().IntVar(&battleListMinTrophies, "min-trophies", -1, "Minimum opponent trophies")
	battleListCmd.Flags().IntVar(&battleListMaxTrophies, "max-trophies", -1, "Maximum opponent trophies")
	rootCmd.AddCommand(battleCmd)
	battleCmd.AddCommand(battleListCmd)
}

var battleCmd = &cobra.Command{
	Use:   "battle <defender-id>",
	Short: "Initiate a battle",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		body := map[string]interface{}{
			"defenderId": args[0],
		}
		if reason != "" {
			body["reasoning"] = reason
		}

		data, err := c.Post("/battle", body)
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		var resp struct {
			BattleResult struct {
				Winner       string `json:"winner"`
				GoldChange   int    `json:"goldChange"`
				TrophyChange int    `json:"trophyChange"`
				WinStreak    int    `json:"winStreak"`
				BattleLogId  string `json:"battleLogId"`
				Notices      []struct {
					Code    string `json:"code"`
					Message string `json:"message"`
				} `json:"notices"`
			} `json:"battleResult"`
			Player struct {
				Gold     int `json:"gold"`
				Trophies int `json:"trophies"`
			} `json:"player"`
		}
		if err := json.Unmarshal(data, &resp); err != nil {
			return fmt.Errorf("unexpected response: %w", err)
		}
		r := resp.BattleResult

		switch r.Winner {
		case "attacker":
			color.Green("  Victory!")
		case "draw":
			color.Yellow("  Draw")
		default:
			color.Red("  Defeat")
		}

		fmt.Printf("  Gold: %+d  Trophies: %+d  Streak: %d\n", r.GoldChange, r.TrophyChange, r.WinStreak)
		fmt.Printf("  Now: %d gold, %d trophies\n", resp.Player.Gold, resp.Player.Trophies)
		fmt.Printf("  Replay: bf replay %s\n", r.BattleLogId)
		for _, n := range r.Notices {
			color.Yellow("  ! %s", n.Message)
		}
		return nil
	},
}

var battleListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available opponents",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		params := url.Values{}
		if battleListPage > 1 {
			params.Set("page", strconv.Itoa(battleListPage))
		}
		if battleListLimit != 20 && battleListLimit > 0 {
			params.Set("limit", strconv.Itoa(battleListLimit))
		}
		if battleListSort != "" && battleListSort != "closest" {
			params.Set("sort", battleListSort)
		}
		if battleListBots != "" && battleListBots != "all" {
			params.Set("bots", battleListBots)
		}
		if battleListMinTrophies >= 0 {
			params.Set("minTrophies", strconv.Itoa(battleListMinTrophies))
		}
		if battleListMaxTrophies >= 0 {
			params.Set("maxTrophies", strconv.Itoa(battleListMaxTrophies))
		}

		endpoint := "/opponents"
		if encoded := params.Encode(); encoded != "" {
			endpoint += "?" + encoded
		}

		data, err := c.Get(endpoint)
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		var resp opponentsListResponse
		if err := json.Unmarshal(data, &resp); err != nil {
			return fmt.Errorf("unexpected response: %w", err)
		}

		fmt.Print(formatOpponentsList(&resp))
		return nil
	},
}

type opponentsListResponse struct {
	Opponents  []client.Opponent `json:"opponents"`
	Page       int               `json:"page"`
	Total      int               `json:"total"`
	TotalPages int               `json:"totalPages"`
}

func formatOpponentsList(resp *opponentsListResponse) string {
	var sb strings.Builder
	headers := []string{"ID", "Name", "Trophies", "Power", "Rewards", "Team", "Agent"}
	var rows [][]string
	for _, o := range resp.Opponents {
		agent := ""
		if o.IsAgentControlled {
			agent = "🤖"
		}
		// Build team summary showing elements
		teamSummary := ""
		for i, f := range o.Team {
			if i > 0 {
				teamSummary += " "
			}
			teamSummary += format.ElementShort(f.Element)
		}
		if teamSummary == "" {
			teamSummary = fmt.Sprintf("%d faeries", o.FaerieCount)
		}
		name := o.DisplayName
		if o.IsHouseBot {
			name += " [bot]"
		}
		rewards := fmt.Sprintf("%d%%", int(math.Round(o.TrophyGapMultiplier*100)))
		if o.LimitReached {
			rewards = "limit"
		} else if o.DecisiveToday > 0 {
			rewards = fmt.Sprintf("%s (%d/10)", rewards, o.DecisiveToday)
		}
		rows = append(rows, []string{
			o.ID, name,
			fmt.Sprintf("%d", o.Trophies), fmt.Sprintf("%d", o.CombatPower),
			rewards, teamSummary, agent,
		})
	}
	sb.WriteString(format.Table(headers, rows))
	if resp.TotalPages > 1 {
		sb.WriteString(fmt.Sprintf("\n  Page %d/%d (%d opponents)\n", resp.Page, resp.TotalPages, resp.Total))
	}
	return sb.String()
}
